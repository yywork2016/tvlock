// 小程序数据层冒烟：在 Node 里桩化 wx，跑通「本地预览」模式的读写路径。
// 不覆盖真机 UI，只保证 store/api/mock 的方法签名与返回结构一致。

const path = require('path');
const assert = require('assert');

const storage = new Map();
global.wx = {
  getStorageSync: key => (storage.has(key) ? storage.get(key) : ''),
  setStorageSync: (key, value) => storage.set(key, value),
  removeStorageSync: key => storage.delete(key),
  getStorageInfoSync: () => ({ keys: Array.from(storage.keys()) }),
  showToast: () => {},
  showModal: () => {},
  request: () => {
    throw new Error('网络请求不应在冒烟测试中发生');
  },
  connectSocket: () => ({ onOpen() {}, onMessage() {}, onClose() {}, onError() {}, close() {}, send() {} }),
  onNetworkStatusChange: () => {},
};

const store = require(path.join(process.cwd(), 'utils', 'store.js'));

async function main() {
  store.setConnection({ mode: 'demo', baseUrl: 'http://127.0.0.1:1' });
  assert.strictEqual(store.isDemo(), true, 'demo mode should be active');

  const session = await store.getSession();
  assert.ok(session && session.user, 'demo session missing');

  // 题库分页返回结构
  const page1 = await store.listQuestions({ source: 'custom', page: 1, page_size: 2 });
  assert.ok(Array.isArray(page1.items), 'items must be an array');
  assert.strictEqual(typeof page1.total, 'number');
  assert.strictEqual(page1.page, 1);
  assert.strictEqual(page1.page_size, 2);
  assert.ok(page1.items.length <= 2);
  assert.strictEqual(typeof page1.has_more, 'boolean');

  // 订阅与订单：本地预览必须给出「有套餐但没有支付通道」的明确状态，
  // 而不是让页面显示一个点了没反应的按钮。
  const subscription = await store.getSubscription();
  assert.strictEqual(subscription.pay_enabled, false, 'demo must not pretend pay is ready');
  assert.strictEqual(subscription.plans.length, 2, 'two plans expected');
  assert.ok(subscription.plans[0].price_label, 'price label missing');
  const plans = await store.listPlans();
  assert.strictEqual(plans.plans.length, 2);
  let payRejected = false;
  try {
    await store.createOrder('monthly');
  } catch (error) {
    payRejected = /未接入/.test(error.message);
  }
  assert.ok(payRejected, 'demo createOrder must reject with a clear reason');
  const orders = await store.listOrders();
  assert.ok(Array.isArray(orders));

  const builtin = await store.listQuestions({ source: 'builtin', page: 1, page_size: 1 });
  assert.strictEqual(builtin.items.length <= 1, true);
  assert.ok(builtin.total > 0, 'builtin pool should not be empty');

  // 单题按 ID 直取（分页后仍可用）
  const first = page1.items[0] || builtin.items[0];
  const one = await store.getQuestion(first.id);
  assert.strictEqual(one.id, first.id);

  // PIN：首次设置无需旧 PIN，修改需要旧 PIN，关闭也需要
  await store.setPin('123456');
  await assert.rejects(() => store.setPin('654321'), /原 PIN/, 'changing pin without old pin must fail');
  await store.setPin('654321', '123456');
  const verifyOk = await store.verifyPin('654321');
  assert.strictEqual(verifyOk.valid, true);
  const verifyBad = await store.verifyPin('000000');
  assert.strictEqual(verifyBad.valid, false);
  await store.setPin('', '654321');
  const disabled = await store.getPin();
  assert.strictEqual(disabled.enabled, false);

  // 注销：清空本地会话与数据
  await store.deleteAccount('注销', '');
  const afterDelete = await store.getPin();
  assert.strictEqual(afterDelete.enabled, false);

  console.log('smoke OK');
}

main().catch(error => {
  console.error(error);
  process.exit(1);
});
