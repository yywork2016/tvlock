-- 由 tools/import-questions.js 自动生成，请勿手工编辑。
-- 数据源：server/internal/store/questions_g8a.json（八年级上册 · 2026 秋新版教材）
-- 幂等：按题目 ID 使用 INSERT OR IGNORE，重复执行不会新增或覆盖已有题目；
--       末尾的年级迁移只命中旧值 grade=7 的内置题，重复执行无副作用。
-- 用法：先备份数据库，再执行 sqlite3 <数据库文件> < 本文件
-- 前置：目标库需已由新版服务启动过一次（补出 chapter/topic/stars 列与题组、学习计划相关表）。
BEGIN;
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_01', 'chinese', 8, 'judge', '《我三十万大军胜利南渡长江》《人民解放军百万大军横渡长江》这两则消息都是毛泽东撰写的。', '["正确","错误"]', '{"correct_index":0}', '【八上·语文·第一单元 新闻阅读】两篇合称《消息二则》，作者毛泽东，写于 1949 年渡江战役期间。', 'easy', '第一单元 活动·探究', '消息二则', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_02', 'chinese', 8, 'choice', '《“飞天”凌空——跳水姑娘吕伟夺魁记》主要属于下列哪一种新闻体裁？', '["消息","新闻特写","新闻评论","调查报告"]', '{"correct_index":1}', '【八上·语文·第一单元 新闻阅读】课文抓住吕伟跳水的瞬间做细致描绘，是典型的新闻特写，与《消息二则》的简明报道不同。', 'hard', '第一单元 活动·探究', '新闻体裁辨析', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_03', 'chinese', 8, 'choice', '《藤野先生》选自鲁迅的哪一部散文集？', '["《朝花夕拾》","《呐喊》","《彷徨》","《野草》"]', '{"correct_index":0}', '【八上·语文·第二单元】《藤野先生》回忆作者在日本仙台学医时的老师，收入回忆性散文集《朝花夕拾》。', 'normal', '第二单元 传记与回忆性散文', '藤野先生', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_04', 'chinese', 8, 'choice', '《三峡》一文的作者和出处对应正确的是？', '["郦道元《水经注》","陶弘景《答谢中书书》","吴均《与朱元思书》","苏轼《记承天寺夜游》"]', '{"correct_index":0}', '【八上·语文·第三单元】《三峡》选自北魏地理学家郦道元的《水经注》，以凝练笔墨写三峡山水。', 'easy', '第三单元 山水小品', '三峡', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_05', 'chinese', 8, 'choice', '“大漠孤烟直，长河落日圆”出自哪一首诗？', '["《使至塞上》","《黄鹤楼》","《渡荆门送别》","《钱塘湖春行》"]', '{"correct_index":0}', '【八上·语文·第三单元 唐诗五首】出自王维《使至塞上》，以线条与几何感写出边塞的辽阔苍茫。', 'normal', '第三单元 唐诗五首', '使至塞上', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_06', 'chinese', 8, 'choice', '《背影》的作者是？', '["朱自清","茅盾","汪曾祺","鲁迅"]', '{"correct_index":0}', '【八上·语文·第四单元】《背影》是朱自清的叙事散文，以父亲买橘子时的背影为线索写父子深情。', 'easy', '第四单元 散文', '背影', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_07', 'chinese', 8, 'choice', '《中国石拱桥》举赵州桥、卢沟桥为例来说明中国石拱桥的特点，主要运用的说明方法是？', '["举例子","打比方","下定义","分类别"]', '{"correct_index":0}', '【八上·语文·第五单元】用具体桥梁实例把抽象特征讲清楚，是举例子；文中同时还用了列数字、作比较等方法。', 'normal', '第五单元 说明文', '说明方法', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_08', 'chinese', 8, 'choice', '“烽火连三月，家书抵万金”出自？', '["杜甫《春望》","杜牧《赤壁》","李贺《雁门太守行》","陶渊明《饮酒》"]', '{"correct_index":0}', '【八上·语文·第六单元 诗词五首】出自杜甫《春望》，写安史之乱中家书之珍贵。', 'easy', '第六单元 诗词五首', '春望', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_09', 'chinese', 8, 'choice', '《周亚夫军细柳》一文出自？', '["司马迁《史记》","班固《汉书》","《左传》","《战国策》"]', '{"correct_index":0}', '【八上·语文·第六单元】选自司马迁《史记·绛侯周勃世家》，通过对比烘托周亚夫治军严明。', 'easy', '第六单元 古文', '周亚夫军细柳', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_10', 'chinese', 8, 'choice', '“富贵不能淫，贫贱不能移，威武不能屈”出自？', '["《孟子》","《论语》","《列子》","《史记》"]', '{"correct_index":0}', '【八上·语文·第六单元】《孟子》三章中《富贵不能淫》一段提出大丈夫的标准。', 'normal', '第六单元 《孟子》三章', '富贵不能淫', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_01', 'math', 8, 'choice', '任意三角形的三个内角之和等于多少？', '["90°","180°","270°","360°"]', '{"correct_index":1}', '【八上·数学·第十三章 三角形】三角形内角和定理：三个内角的和等于 180°。', 'easy', '第十三章 三角形', '三角形的内角', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_02', 'math', 8, 'choice', '三角形已有两边长分别为 3 和 5，第三边 x 的取值范围是？', '["2 < x < 8","3 < x < 5","1 < x < 8","2 < x < 5"]', '{"correct_index":0}', '【八上·数学·第十三章 三角形】两边之差 < 第三边 < 两边之和，即 5−3 < x < 5+3，得 2 < x < 8。', 'normal', '第十三章 三角形', '三角形的边', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_03', 'math', 8, 'choice', '三角形的一个外角为 120°，与它不相邻的两个内角中一个是 50°，另一个是？', '["50°","60°","70°","80°"]', '{"correct_index":2}', '【八上·数学·第十三章 三角形】外角等于与它不相邻的两个内角之和，120° − 50° = 70°。', 'normal', '第十三章 三角形', '三角形的外角', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_04', 'math', 8, 'choice', '下列条件中，不能判定两个三角形全等的是？', '["三边分别相等（SSS）","两边及其夹角分别相等（SAS）","两角及其夹边分别相等（ASA）","两边及其中一边的对角分别相等（SSA）"]', '{"correct_index":3}', '【八上·数学·第十四章 全等三角形】SSA 可能对应两种不同形状，不能判定全等；可用的是 SSS、SAS、ASA、AAS 和直角三角形的 HL。', 'hard', '第十四章 全等三角形', '全等的判定', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_05', 'math', 8, 'choice', '等腰三角形的顶角是 80°，它的一个底角是？', '["40°","50°","60°","80°"]', '{"correct_index":1}', '【八上·数学·第十五章 轴对称】等边对等角，两个底角相等：(180° − 80°) ÷ 2 = 50°。', 'easy', '第十五章 轴对称', '等腰三角形', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_06', 'math', 8, 'judge', '等边三角形的每一个内角都是 60°。', '["正确","错误"]', '{"correct_index":0}', '【八上·数学·第十五章 轴对称】等边三角形三角相等，180° ÷ 3 = 60°。', 'easy', '第十五章 轴对称', '等边三角形', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_07', 'math', 8, 'choice', '计算 a³ · a² 的结果是？', '["a⁵","a⁶","a⁹","2a³"]', '{"correct_index":0}', '【八上·数学·第十六章 整式的乘法】同底数幂相乘，底数不变、指数相加：a³ · a² = a⁵。', 'easy', '第十六章 整式的乘法', '同底数幂的乘法', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_08', 'math', 8, 'choice', '利用乘法公式计算 (x + 3)(x − 3)，结果是？', '["x² − 9","x² + 9","x² − 6x + 9","x² + 6x + 9"]', '{"correct_index":0}', '【八上·数学·第十六章 整式的乘法】平方差公式 (a+b)(a−b)=a²−b²，故为 x² − 3² = x² − 9。', 'normal', '第十六章 整式的乘法', '平方差公式', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_09', 'math', 8, 'choice', '把 x² − 9 分解因式，结果是？', '["(x + 3)(x − 3)","(x − 3)²","(x + 9)(x − 9)","x(x − 9)"]', '{"correct_index":0}', '【八上·数学·第十七章 因式分解】逆用平方差公式：x² − 3² = (x+3)(x−3)。因式分解与整式乘法互为逆运算。', 'normal', '第十七章 因式分解', '公式法', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_10', 'math', 8, 'choice', '分式 1/(x − 2) 有意义的条件是？', '["x ≠ 2","x ≠ 0","x > 2","x ≠ −2"]', '{"correct_index":0}', '【八上·数学·第十八章 分式】分式的分母不能为 0，即 x − 2 ≠ 0，所以 x ≠ 2。', 'normal', '第十八章 分式', '分式有意义的条件', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_01', 'english', 8, 'choice', 'Unit 1 Happy Holiday：— Where ___ you go on vacation? — I went to the mountains.', '["did","do","are","does"]', '{"correct_index":0}', '【八上·英语·Unit 1 Happy Holiday】谈论过去的假期经历用一般过去时，特殊疑问句借助助动词 did，后面动词用原形 go。', 'easy', 'Unit 1 Happy Holiday', '一般过去时特殊疑问句', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_02', 'english', 8, 'choice', '动词 go 的一般过去式是？', '["go","goes","went","gone"]', '{"correct_index":2}', '【八上·英语·Unit 1 Happy Holiday】go 是不规则动词，过去式 went；gone 是过去分词，不能单独作谓语。', 'easy', 'Unit 1 Happy Holiday', '不规则动词过去式', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_03', 'english', 8, 'choice', 'Unit 3 Same or Different?：Tom is ___ than his brother.', '["tall","taller","tallest","the tallest"]', '{"correct_index":1}', '【八上·英语·Unit 3 Same or Different?】句中有 than，两者比较要用比较级 taller。', 'easy', 'Unit 3 Same or Different?', '形容词比较级', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_04', 'english', 8, 'choice', 'Unit 4 Amazing Plants and Animals：This is the ___ movie theater in town.', '["good","better","best","well"]', '{"correct_index":2}', '【八上·英语·Unit 4 Amazing Plants and Animals】the 加 in town 表示三者以上的比较范围，用最高级 best（good 的最高级）。', 'normal', 'Unit 4 Amazing Plants and Animals', '形容词最高级', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_05', 'english', 8, 'choice', 'Unit 3：Lily is as ___ as Lucy. 两人一样高，应填？', '["taller","tall","tallest","the taller"]', '{"correct_index":1}', '【八上·英语·Unit 3 Same or Different?】as + 形容词原级 + as 表示同级比较，中间必须用原级 tall。', 'normal', 'Unit 3 Same or Different?', 'as...as 同级比较', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_06', 'english', 8, 'choice', 'Unit 5 What a Delicious Meal!：___ delicious meal it is!', '["What a","What","How","How a"]', '{"correct_index":0}', '【八上·英语·Unit 5 What a Delicious Meal!】What + a/an + 形容词 + 可数名词单数 + 主语 + 谓语！故用 What a。', 'normal', 'Unit 5 What a Delicious Meal!', 'What 引导的感叹句', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_07', 'english', 8, 'choice', 'Unit 6 Plan for Yourself：I ___ study computer science next year.', '["am going to","went","goes","was"]', '{"correct_index":0}', '【八上·英语·Unit 6 Plan for Yourself】表示事先的计划、打算用 be going to + 动词原形；next year 是将来时间。', 'normal', 'Unit 6 Plan for Yourself', 'be going to 表计划', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_08', 'english', 8, 'choice', 'Unit 7 When Tomorrow Comes：People ___ have robots in the future.', '["will","did","are","were"]', '{"correct_index":0}', '【八上·英语·Unit 7 When Tomorrow Comes】对未来的预测用 will + 动词原形，in the future 是将来时间标志。', 'easy', 'Unit 7 When Tomorrow Comes', 'will 表将来', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_09', 'english', 8, 'choice', 'Unit 2 Home Sweet Home：Could you please ___ the rubbish?（把垃圾拿出去）', '["take out","take off","take up","take away"]', '{"correct_index":0}', '【八上·英语·Unit 2 Home Sweet Home】take out the rubbish 意为「倒垃圾／把垃圾拿出去」；take off 是脱下、起飞。', 'normal', 'Unit 2 Home Sweet Home', '家务劳动短语', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_10', 'english', 8, 'judge', 'Unit 8：在 if 引导的条件状语从句中，主句用一般将来时时，从句常用一般现在时表示将来（即「主将从现」）。', '["正确","错误"]', '{"correct_index":0}', '【八上·英语·Unit 8 Let''s Communicate!】如 If it rains tomorrow, we will stay at home. 从句用一般现在时代替将来时。', 'hard', 'Unit 8 Let''s Communicate!', 'if 条件状语从句', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_01', 'physics', 8, 'choice', '声音不能在下列哪一种环境中传播？', '["真空","空气","水","钢铁"]', '{"correct_index":0}', '【八上·物理·第二章 声现象】声音的传播需要介质，固体、液体、气体都能传声，真空不能传声。', 'easy', '第二章 声现象', '声音的传播条件', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_02', 'physics', 8, 'choice', '速度的计算公式是？', '["v = s / t","v = t / s","v = s × t","v = s + t"]', '{"correct_index":0}', '【八上·物理·第一章 机械运动】速度等于路程与时间之比 v = s/t，国际单位是 m/s。', 'easy', '第一章 机械运动', '运动的快慢', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_03', 'physics', 8, 'judge', '把质量为 1 kg 的铁块从地球带到月球，它的质量仍是 1 kg。', '["正确","错误"]', '{"correct_index":0}', '【八上·物理·第六章 质量与密度】质量是物体的属性，不随位置、形状、状态、温度改变；改变的是重力（重量）。', 'normal', '第六章 质量与密度', '质量是物体的属性', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_04', 'physics', 8, 'choice', '成语「震耳欲聋」主要描述声音的哪个特性？', '["音调","响度","音色","频率"]', '{"correct_index":1}', '【八上·物理·第二章 声现象】响度与振幅和距离有关；音调由频率决定，音色由发声体本身决定。', 'normal', '第二章 声现象', '声音的特性', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_05', 'physics', 8, 'choice', '下列物态变化过程中，需要放出热量的是？', '["熔化","汽化","升华","液化"]', '{"correct_index":3}', '【八上·物理·第三章 物态变化】熔化、汽化、升华都吸热；凝固、液化、凝华放热。', 'normal', '第三章 物态变化', '物态变化的吸放热', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_06', 'physics', 8, 'choice', '物体在平面镜中所成的像是？', '["倒立、缩小的实像","等大、正立的虚像","倒立、放大的实像","正立、放大的虚像"]', '{"correct_index":1}', '【八上·物理·第四章 光现象】平面镜成像特点：像与物等大、正立、虚像，像与物到镜面的距离相等，左右相反。', 'normal', '第四章 光现象', '平面镜成像', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_07', 'physics', 8, 'choice', '光从空气斜射入水中时，折射角与入射角的大小关系是？', '["折射角大于入射角","折射角小于入射角","折射角等于入射角","无法确定"]', '{"correct_index":1}', '【八上·物理·第四章 光现象】光从空气斜射入水或玻璃等更密的介质时，折射光线靠近法线，折射角小于入射角。', 'normal', '第四章 光现象', '光的折射规律', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_08', 'physics', 8, 'choice', '照相机拍摄远处景物时，镜头在底片（感光元件）上成的是？', '["倒立、缩小的实像","倒立、放大的实像","正立、放大的虚像","正立、等大的虚像"]', '{"correct_index":0}', '【八上·物理·第五章 透镜及其应用】物距 u > 2f 时，凸透镜成倒立、缩小的实像，应用是照相机。', 'normal', '第五章 透镜及其应用', '凸透镜成像规律', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_09', 'physics', 8, 'choice', '在常温常压下，水的密度约为？', '["1.0 × 10³ kg/m³","1.0 × 10² kg/m³","1.0 × 10⁶ kg/m³","0.1 × 10³ kg/m³"]', '{"correct_index":0}', '【八上·物理·第六章 质量与密度】水的密度是 1.0 × 10³ kg/m³，也等于 1 g/cm³，常作为密度计算的基准。', 'easy', '第六章 质量与密度', '密度', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_10', 'physics', 8, 'choice', '新版教材跨学科实践「制作隔音房间模型」，主要对应控制噪声的哪条途径？', '["在声源处减弱","在传播过程中减弱","在人耳处减弱","阻止物体振动发声"]', '{"correct_index":1}', '【八上·物理·第二章 跨学科实践】隔音材料阻断声音的传播路径，属于在传播过程中减弱噪声；戴耳塞才是人耳处减弱。', 'hard', '第二章 跨学科实践', '噪声的控制', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_ethics_01', 'ethics', 8, 'choice', '教材指出，人的身份是在什么中确定的？', '["家庭出身","社会关系","个人愿望","生理特征"]', '{"correct_index":1}', '【八上·道法·第一课 丰富的社会生活】人的身份是在社会关系中确定的；在不同的社会关系中，我们具有不同的身份。', 'easy', '第一单元 走进社会生活', '我们都是社会的一员', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_ethics_02', 'ethics', 8, 'choice', '按建立的基础划分，同学、同事之间的关系属于？', '["血缘关系","地缘关系","业缘关系","亲属关系"]', '{"correct_index":2}', '【八上·道法·第一课 丰富的社会生活】社会关系可分为血缘关系、地缘关系和业缘关系；以社会分工为基础形成的是业缘关系。', 'normal', '第一单元 走进社会生活', '社会关系的类型', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_ethics_03', 'ethics', 8, 'choice', '下列行为中，属于亲社会行为的是？', '["沉迷网络游戏，拒绝与人交流","主动参加社区志愿服务","只关心自己的成绩，从不参与集体活动","随意转发未经核实的网络消息"]', '{"correct_index":1}', '【八上·道法·第二课 在社会中健康成长】谦让、分享、合作、帮助他人、关心社会发展都是亲社会行为，在人际交往和社会实践中养成。', 'easy', '第一单元 走进社会生活', '养成亲社会行为', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_ethics_04', 'ethics', 8, 'judge', '网络空间是虚拟的，因此在网上可以不受道德和法律的约束。', '["正确","错误"]', '{"correct_index":1}', '【八上·道法·第三课 共建网络美好家园】网络空间同样要遵守道德与法律，要提升媒介素养、理性参与网络生活，共同营造清朗空间。', 'easy', '第一单元 走进社会生活', '营造清朗空间', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_ethics_05', 'ethics', 8, 'choice', '维护秩序所依靠的社会规则主要包括？', '["只有法律","道德、纪律、法律等","只有校规校纪","只有风俗习惯"]', '{"correct_index":1}', '【八上·道法·第四课 遵守社会规则】社会规则是人们为了维护有秩序的社会环境而共同遵守的规则，包括道德、纪律、法律等。', 'easy', '第二单元 维护社会秩序', '维护秩序靠规则', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_ethics_06', 'ethics', 8, 'choice', '关于自由与规则的关系，正确的认识是？', '["自由就是不受任何限制","规则划定自由的边界，同时保障人们的自由","规则与自由完全对立","有了规则就没有自由"]', '{"correct_index":1}', '【八上·道法·第四课 遵守社会规则】自由与规则不可分：社会规则划定了自由的边界，也是人们享有自由的保障。', 'normal', '第二单元 维护社会秩序', '自由与规则', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_ethics_07', 'ethics', 8, 'choice', '下列做法符合「文明有礼」要求的是？', '["态度谦和、用语文明、举止端庄","只要成绩好，言行不必讲究","与人有分歧就大声争执","尽量回避与所有人交往"]', '{"correct_index":0}', '【八上·道法·第五课 社会生活讲道德】文明有礼体现在语言文明、仪表端庄、举止文明等方面，需要从小事做起。', 'easy', '第二单元 维护社会秩序', '文明有礼', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_ethics_08', 'ethics', 8, 'choice', '合法权益受到侵害时，「学会依法办事」要求我们？', '["通过法治方式表达诉求、依法维权","找人私下报复","忍气吞声、不再追究","在网上随意发泄情绪"]', '{"correct_index":0}', '【八上·道法·第六课 提升法治素养】要树立法治观念，遇事找法、解决问题靠法，通过法治方式表达诉求和愿望。', 'normal', '第二单元 维护社会秩序', '学会依法办事', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_ethics_09', 'ethics', 8, 'choice', '总体国家安全观以什么为根本？', '["人民安全","政治安全","经济安全","军事安全"]', '{"correct_index":1}', '【八上·道法·第十二课 树立总体国家安全观】总体国家安全观以人民安全为宗旨、以政治安全为根本、以经济安全为基础，以军事、科技、文化、社会安全为保障。', 'hard', '第四单元 维护国家利益', '总体国家安全观', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_ethics_10', 'ethics', 8, 'judge', '国家利益与个人利益息息相关，维护国家利益是每个公民的责任。', '["正确","错误"]', '{"correct_index":0}', '【八上·道法·第十课 国家利益至上】国家利益是人民利益的集中表现，国家利益高于一切，人人都要自觉维护。', 'normal', '第四单元 维护国家利益', '国家利益至上', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_history_01', 'history', 8, 'choice', '标志着中国近代史开端的重大事件是？', '["鸦片战争","洋务运动","戊戌变法","辛亥革命"]', '{"correct_index":0}', '【八上·历史·第1课 鸦片战争】1840 年鸦片战争后中国开始沦为半殖民地半封建社会，成为中国近代史的开端。', 'easy', '第一单元 中国开始沦为半殖民地半封建社会', '鸦片战争', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_history_02', 'history', 8, 'choice', '中国近代史上第一个丧权辱国的不平等条约是？', '["中英《南京条约》","《北京条约》","《马关条约》","《辛丑条约》"]', '{"correct_index":0}', '【八上·历史·第1课 鸦片战争】1842 年签订的中英《南京条约》规定开放五口通商、割香港岛、赔款等，是中国近代第一个不平等条约。', 'easy', '第一单元 中国开始沦为半殖民地半封建社会', '《南京条约》', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_history_03', 'history', 8, 'choice', '19 世纪 60 年代起的洋务运动，前期和后期打出的口号分别是？', '["「自强」「求富」","「民主」「科学」","「变法图强」","「扶清灭洋」"]', '{"correct_index":0}', '【八上·历史·第4课 洋务运动和边疆危机】洋务派前期以「自强」为口号创办军事工业，后期以「求富」为口号创办民用企业，是中国早期现代化的初步探索。', 'normal', '第二单元 早期现代化的初步探索和民族危机加剧', '洋务运动', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_history_04', 'history', 8, 'choice', '1898 年的戊戌变法又被称为？', '["百日维新","洋务新政","辛亥革命","新文化运动"]', '{"correct_index":0}', '【八上·历史·第6课 戊戌变法】变法从 1898 年 6 月到 9 月共持续 103 天，故称「百日维新」。', 'normal', '第二单元 早期现代化的初步探索和民族危机加剧', '戊戌变法', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_history_05', 'history', 8, 'choice', '辛亥革命最重要的历史功绩是？', '["推翻清王朝统治，结束两千多年君主专制制度","完成反帝反封建任务","实现国家工业化","建立社会主义制度"]', '{"correct_index":0}', '【八上·历史·第9课 辛亥革命】1911 年辛亥革命推翻了清王朝统治，宣告了中国两千多年君主专制制度的终结，开创了完全意义上的近代民族民主革命。', 'normal', '第三单元 资产阶级民主革命与中华民国的建立', '辛亥革命', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_history_06', 'history', 8, 'choice', '1919 年五四运动标志着？', '["旧民主主义革命的开端","中国新民主主义革命的开端","社会主义革命的完成","改革开放的起点"]', '{"correct_index":1}', '【八上·历史·第11课 五四运动】五四运动中工人阶级开始登上政治舞台，是中国新民主主义革命的开端。', 'hard', '第四单元 新民主主义革命的兴起', '五四运动', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_history_07', 'history', 8, 'choice', '中国共产党诞生（中共一大召开）是在哪一年？', '["1919 年","1921 年","1935 年","1949 年"]', '{"correct_index":1}', '【八上·历史·第12课 中国共产党诞生】1921 年 7 月中共一大在上海召开，后转移到浙江嘉兴南湖的游船上继续举行。', 'easy', '第四单元 新民主主义革命的兴起', '中国共产党诞生', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_history_08', 'history', 8, 'choice', '被称为党的历史上一个生死攸关的转折点的会议是？', '["八七会议","遵义会议","中共一大","中共七大"]', '{"correct_index":1}', '【八上·历史·第15课 中国工农红军长征与遵义会议】1935 年 1 月长征途中召开的遵义会议，开始确立以毛泽东为主要代表的马克思主义正确路线在党中央的领导地位。', 'normal', '第五单元 从国共合作到农村革命根据地的建立', '遵义会议', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_history_09', 'history', 8, 'choice', '标志着中国全民族抗战开始的事件是？', '["九一八事变","西安事变","七七事变","五四运动"]', '{"correct_index":2}', '【八上·历史·第17课 七七事变与全民族抗战】1937 年 7 月 7 日卢沟桥事变（七七事变）后，以国共合作为主体的抗日民族统一战线正式建立，全民族抗战开始。', 'normal', '第六单元 中华民族的抗日战争', '七七事变', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_history_10', 'history', 8, 'judge', '人民解放战争中的辽沈、淮海、平津三大战役，基本上消灭了国民党军队的主力。', '["正确","错误"]', '{"correct_index":0}', '【八上·历史·第21课 人民解放战争的胜利】三大战役共歼灭和改编国民党军队 150 多万人，基本上消灭了其主力，大大加速了人民解放战争在全国的胜利。', 'normal', '第七单元 人民解放战争', '三大战役', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_geography_01', 'geography', 8, 'choice', '我国陆地领土面积约为？', '["960 万平方千米","96 万平方千米","300 万平方千米","1260 万平方千米"]', '{"correct_index":0}', '【八上·地理·第一章 疆域】我国陆地领土面积约 960 万平方千米，居世界第三位；此外还有广阔的管辖海域。', 'easy', '第一章 从世界看中国', '疆域', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_geography_02', 'geography', 8, 'choice', '我国共有多少个省级行政区域？', '["23 个","31 个","34 个","56 个"]', '{"correct_index":2}', '【八上·地理·第一章 疆域】共 34 个省级行政区域：23 个省、5 个自治区、4 个直辖市和 2 个特别行政区；香港、澳门是中国的特别行政区，台湾是中国的一个省，都是中国领土不可分割的部分。', 'easy', '第一章 从世界看中国', '行政区划', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_geography_03', 'geography', 8, 'choice', '我国人口地理分布的重要分界线是？', '["黑河—腾冲线","秦岭—淮河线","长城一线","大兴安岭—太行山一线"]', '{"correct_index":0}', '【八上·地理·第一章 人口】黑龙江黑河至云南腾冲一线是我国人口地理分界线，线东南人口稠密、西北人口稀疏。', 'normal', '第一章 从世界看中国', '人口分布', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_geography_04', 'geography', 8, 'choice', '我国民族分布的特点是？', '["大散居、小聚居、交错杂居","全部集中在东部沿海","各地均匀混合分布","只分布在边疆省区"]', '{"correct_index":0}', '【八上·地理·第一章 民族】我国各民族分布呈现大散居、小聚居、交错杂居的特点，汉族分布最广，少数民族主要分布在西南、西北和东北地区。', 'normal', '第一章 从世界看中国', '民族分布', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_geography_05', 'geography', 8, 'choice', '我国地势的基本特点是？', '["东高西低，呈阶梯状","西高东低，呈三级阶梯状分布","中间高、四周低","南北高、中部低"]', '{"correct_index":1}', '【八上·地理·第二章 地形】地势西高东低、呈三级阶梯状分布，有利于海洋湿润气流深入内陆，也使许多大河滚滚东流。', 'easy', '第二章 中国的自然环境', '地形和地势', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_geography_06', 'geography', 8, 'choice', '我国地势第一、二级阶梯的分界线是？', '["昆仑山脉—祁连山脉—横断山脉","大兴安岭—太行山—巫山—雪峰山","秦岭—淮河一线","长城一线"]', '{"correct_index":0}', '【八上·地理·第二章 地形】一二阶梯界线为昆仑山—祁连山—横断山；大兴安岭—太行山—巫山—雪峰山是二三阶梯界线。', 'hard', '第二章 中国的自然环境', '三级阶梯界线', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_geography_07', 'geography', 8, 'choice', '秦岭—淮河一线大致与下列哪组界线一致？', '["1 月 0℃ 等温线与 800 毫米年等降水量线","季风区与非季风区分界线","地势第一、二级阶梯分界线","内流区与外流区分界线"]', '{"correct_index":0}', '【八上·地理·第二章 气候】秦岭—淮河一线大致与 1 月 0℃ 等温线、800 毫米年等降水量线重合，是暖温带与亚热带、湿润区与半湿润区的重要分界。', 'hard', '第二章 中国的自然环境', '秦岭—淮河线', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_geography_08', 'geography', 8, 'choice', '黄河下游形成「地上河」的主要原因是？', '["中游流经黄土高原带走大量泥沙，下游流速减慢泥沙淤积","上游冰川融水过多","下游降水量特别大","海水倒灌带起泥沙"]', '{"correct_index":0}', '【八上·地理·第二章 河流与湖泊】黄河中游流经水土流失严重的黄土高原，含沙量大增；进入下游平原后流速减慢、泥沙沉积，河床逐年抬高形成地上河。', 'normal', '第二章 中国的自然环境', '黄河的治理', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_geography_09', 'geography', 8, 'choice', '针对我国水资源「南丰北缺」的空间分布特点，采取的主要工程措施是？', '["跨流域调水（如南水北调）","北水南调","东水西调","无需调配，各地均匀使用"]', '{"correct_index":0}', '【八上·地理·第三章 水资源】跨流域调水可缓解水资源空间分布不均，南水北调是代表性工程；兴修水库主要解决时间（季节）分布不均。', 'normal', '第三章 中国的自然资源', '水资源', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_geography_10', 'geography', 8, 'judge', '建设美丽中国要坚持人与自然和谐共生，走绿色发展道路。', '["正确","错误"]', '{"correct_index":0}', '【八上·地理·第五章 建设美丽中国】第五章「环境保护与发展」强调生态文明建设，坚持绿水青山就是金山银山，实现人与自然和谐共生。', 'easy', '第五章 建设美丽中国', '环境保护与发展', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_biology_01', 'biology', 8, 'choice', '眼球中形似凸透镜、能折射光线并可通过调节看清远近物体的结构是？', '["晶状体","视网膜","瞳孔","巩膜"]', '{"correct_index":0}', '【八上·生物·第六章 人体对外界环境的感知】晶状体像凸透镜，睫状体调节其曲度；视网膜上形成物像并产生神经冲动。', 'easy', '第六章 人体生命活动的调节', '眼与视觉', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_biology_02', 'biology', 8, 'choice', '外界物体在眼球内形成的物像落在哪里？', '["角膜","视网膜","晶状体","玻璃体"]', '{"correct_index":1}', '【八上·生物·第六章 人体对外界环境的感知】物像落在视网膜上，视网膜上的感光细胞产生神经冲动，经视神经传到大脑皮层视觉中枢形成视觉。', 'easy', '第六章 人体生命活动的调节', '视觉的形成', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_biology_03', 'biology', 8, 'choice', '近视眼需要佩戴哪种透镜加以矫正？', '["凸透镜","凹透镜","平面镜","三棱镜"]', '{"correct_index":1}', '【八上·生物·第六章 人体对外界环境的感知】近视眼物像落在视网膜前方，凹透镜对光有发散作用，可使物像后移到视网膜上。', 'easy', '第六章 人体生命活动的调节', '近视及其矫正', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_biology_04', 'biology', 8, 'choice', '神经系统结构和功能的基本单位是？', '["神经元（神经细胞）","反射弧","大脑","脊髓"]', '{"correct_index":0}', '【八上·生物·第六章 神经调节】神经元由细胞体和突起构成，功能是接受刺激、产生并传导兴奋；反射弧是完成反射的结构基础。', 'easy', '第六章 人体生命活动的调节', '神经系统的组成', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_biology_05', 'biology', 8, 'choice', '反射弧中神经冲动传导的正确顺序是？', '["感受器→传入神经→神经中枢→传出神经→效应器","效应器→传入神经→神经中枢→传出神经→感受器","感受器→传出神经→神经中枢→传入神经→效应器","神经中枢→感受器→传入神经→效应器→传出神经"]', '{"correct_index":0}', '【八上·生物·第六章 神经调节】反射弧五个环节缺一不可，任一环节受损反射都不能完成。', 'normal', '第六章 人体生命活动的调节', '反射与反射弧', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_biology_06', 'biology', 8, 'choice', '与语言文字有关的反射（如「谈虎色变」）是？', '["人类特有的复杂反射","所有动物都有的简单反射","婴儿一出生就有的反射","不需要大脑皮层参与的反射"]', '{"correct_index":0}', '【八上·生物·第六章 神经调节】人类能对语言文字的刺激建立复杂反射，这与大脑皮层的语言中枢有关，是人类特有。', 'hard', '第六章 人体生命活动的调节', '简单反射与复杂反射', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_biology_07', 'biology', 8, 'choice', '主要起降低血糖浓度作用的激素是？', '["胰岛素","生长激素","甲状腺激素","肾上腺素"]', '{"correct_index":0}', '【八上·生物·第六章 激素调节】胰岛素由胰岛分泌，能促进血糖的利用和转化、降低血糖浓度；分泌不足会引起糖尿病。', 'normal', '第六章 人体生命活动的调节', '激素调节', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_biology_08', 'biology', 8, 'choice', '传染病流行必须同时具备的三个基本环节是？', '["传染源、传播途径、易感人群","病原体、抗体、疫苗","空气、水、食物","早期、中期、恢复期"]', '{"correct_index":0}', '【八上·生物·第七章 传染病及其预防】三个环节缺一不可，对应的预防措施分别是控制传染源、切断传播途径、保护易感人群。', 'normal', '第七章 健康地生活', '传染病流行的环节', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_biology_09', 'biology', 8, 'choice', '接种疫苗后人体获得的免疫属于？', '["特异性免疫（第三道防线）","非特异性免疫的第一道防线","皮肤和黏膜的屏障作用","与生俱来的先天性免疫"]', '{"correct_index":0}', '【八上·生物·第七章 免疫与免疫规划】疫苗相当于抗原，刺激淋巴细胞产生抗体，只针对特定病原体起作用，属于第三道防线的特异性免疫。', 'hard', '第七章 健康地生活', '免疫与免疫规划', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_biology_10', 'biology', 8, 'judge', '书写食物链时箭头指向捕食者，例如「草 → 兔 → 狐」。', '["正确","错误"]', '{"correct_index":0}', '【八上·生物·第五单元 生态系统的结构和功能】食物链从生产者开始，箭头指向捕食者，表示物质和能量流动的方向；不包含分解者和非生物部分。', 'normal', '第五单元 生态系统', '食物链', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_11', 'chinese', 8, 'choice', '消息中位于正文开头、用简明文字概括最主要事实的部分叫？', '["标题","导语","主体","结语"]', '{"correct_index":1}', '【八上·语文·第一单元 活动·探究】消息结构一般包括标题、导语、主体、背景和结语；导语在正文开头，用最简洁的语言点明核心事实。', 'easy', '第一单元 活动·探究', '消息的结构', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_12', 'chinese', 8, 'judge', '新闻为了吸引读者，可以适当虚构人物对话和细节。', '["正确","错误"]', '{"correct_index":1}', '【八上·语文·第一单元 活动·探究】错误。真实性与时效性是新闻的生命，报道必须以事实为依据，不能虚构、夸大或编造细节。', 'easy', '第一单元 活动·探究', '新闻的真实性与时效性', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_13', 'chinese', 8, 'choice', '《一着惊海天——目击我国航母舰载战斗机首架次成功着舰》主要属于哪种新闻体裁？', '["消息","新闻特写","通讯","新闻评论"]', '{"correct_index":2}', '【八上·语文·第一单元 活动·探究】课文对舰载机着舰过程作完整、生动的现场记述，属于通讯；《“飞天”凌空》聚焦瞬间，才是新闻特写。', 'normal', '第一单元 活动·探究', '新闻体裁辨析', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_14', 'chinese', 8, 'choice', '《回忆鲁迅先生（节选）》的作者是？', '["丁玲","冰心","杨绛","萧红"]', '{"correct_index":3}', '【八上·语文·第二单元 传记与回忆性散文】萧红用大量生活细节回忆鲁迅，与《藤野先生》同属回忆性散文，写法却更细碎自然。', 'easy', '第二单元 传记与回忆性散文', '回忆鲁迅先生', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_15', 'chinese', 8, 'choice', '《美丽的颜色》记述的主要人物是？', '["鲁迅与萧红","居里夫妇","南仁东与同事","司马迁与班固"]', '{"correct_index":1}', '【八上·语文·第二单元 传记与回忆性散文】艾芙·居里记录父母玛丽·居里与皮埃尔·居里在简陋棚屋中提炼镭的历程，「美丽的颜色」指镭发出的荧光。', 'easy', '第二单元 传记与回忆性散文', '美丽的颜色', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_16', 'chinese', 8, 'choice', '八上整本书阅读名著《红星照耀中国》的作者是？', '["埃德加·斯诺","罗素","茅盾","汪曾祺"]', '{"correct_index":0}', '【八上·语文·第二单元 纪实作品阅读】《红星照耀中国》是美国记者埃德加·斯诺深入陕甘宁边区采访后写成的纪实作品，曾译名《西行漫记》。', 'easy', '第二单元 传记与回忆性散文', '《红星照耀中国》', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_17', 'chinese', 8, 'choice', '《答谢中书书》的作者是？', '["郦道元","吴均","陶弘景","苏轼"]', '{"correct_index":2}', '【八上·语文·第三单元 山水小品】南朝陶弘景以「山川之美，古来共谈」开篇；同单元《三峡》的作者是郦道元。', 'easy', '第三单元 山水小品', '答谢中书书', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_18', 'chinese', 8, 'choice', '「庭下如积水空明，水中藻、荇交横」这一写月色的名句出自？', '["《三峡》","《与朱元思书》","《答谢中书书》","《记承天寺夜游》"]', '{"correct_index":3}', '【八上·语文·第三单元 山水小品】苏轼《记承天寺夜游》以积水喻月光、以藻荇喻竹柏影，写贬谪黄州时的月夜闲情。', 'easy', '第三单元 山水小品', '记承天寺夜游', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_19', 'chinese', 8, 'choice', '「晴川历历汉阳树，芳草萋萋鹦鹉洲」出自？', '["王维《使至塞上》","崔颢《黄鹤楼》","李白《渡荆门送别》","王绩《野望》"]', '{"correct_index":1}', '【八上·语文·第三单元 唐诗五首】出自崔颢《黄鹤楼》，颈联对仗工整，是唐人七律名篇。', 'normal', '第三单元 唐诗五首', '黄鹤楼', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_20', 'chinese', 8, 'choice', '「几处早莺争暖树，谁家新燕啄春泥」出自？', '["白居易《钱塘湖春行》","杜甫《春望》","王维《使至塞上》","李白《渡荆门送别》"]', '{"correct_index":0}', '【八上·语文·第三单元 唐诗五首】白居易《钱塘湖春行》以「早莺」「新燕」写出西湖早春的生机。', 'normal', '第三单元 唐诗五首', '钱塘湖春行', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_21', 'chinese', 8, 'choice', '《白杨礼赞》借白杨树赞美北方抗日军民，主要运用的手法是？', '["借景抒情","欲扬先抑","象征（托物言志）","对比论证"]', '{"correct_index":2}', '【八上·语文·第四单元 散文】茅盾以白杨树「不平凡」的形象象征坚强、团结、向上的北方军民，是典型的象征手法。', 'normal', '第四单元 散文', '白杨礼赞', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_22', 'chinese', 8, 'choice', '《昆明的雨》的作者是？', '["朱自清","茅盾","鲁迅","汪曾祺"]', '{"correct_index":3}', '【八上·语文·第四单元 散文】汪曾祺以平淡自然的语言写昆明雨季的菌子、杨梅与人事，与《背影》同属散文单元。', 'easy', '第四单元 散文', '昆明的雨', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_23', 'chinese', 8, 'choice', '八上第四单元推荐整本书阅读的革命题材长篇小说是？', '["《骆驼祥子》","《红岩》","《朝花夕拾》","《西游记》"]', '{"correct_index":1}', '【八上·语文·第四单元 整本书阅读】第四单元整本书阅读是《红岩》，第二单元读的则是纪实作品《红星照耀中国》。', 'easy', '第四单元 散文', '《红岩》整本书阅读', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_24', 'chinese', 8, 'choice', '《苏州园林》的作者是？', '["叶圣陶","茅以昇","周定舫","毛宁"]', '{"correct_index":0}', '【八上·语文·第五单元 说明文】叶圣陶概括苏州园林的总特征：务必使游览者无论站在哪个点上，眼前总是一幅完美的图画。', 'easy', '第五单元 说明文', '苏州园林', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_25', 'chinese', 8, 'choice', '「赵州桥非常雄伟，全长 50.82 米」这句话主要运用的说明方法是？', '["打比方","作比较","分类别","列数字"]', '{"correct_index":3}', '【八上·语文·第五单元 说明文】用确切数据说明事物特征即列数字；《中国石拱桥》中还兼用举例子、作比较等方法。', 'easy', '第五单元 说明文', '说明方法：列数字', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_26', 'chinese', 8, 'choice', '介绍一座建筑时按「由外到内、由主到次」的次序展开，属于哪种说明顺序？', '["时间顺序","空间顺序","逻辑顺序","程序顺序"]', '{"correct_index":1}', '【八上·语文·第五单元 说明文】按方位、部位转移介绍建筑物是空间顺序；讲发展变化用时间顺序，讲原理与因果关系用逻辑顺序。', 'normal', '第五单元 说明文', '说明顺序', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_27', 'chinese', 8, 'choice', '《愚公移山》选自？', '["《孟子》","《史记》","《列子》","《论语》"]', '{"correct_index":2}', '【八上·语文·第六单元 古文】《愚公移山》是《列子》中的寓言，以神话结尾表现坚持不懈、人定胜天的精神。', 'easy', '第六单元 古文', '愚公移山', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_28', 'chinese', 8, 'choice', '「采菊东篱下，悠然见南山」出自？', '["陶渊明《饮酒（其五）》","杜甫《春望》","李贺《雁门太守行》","杜牧《赤壁》"]', '{"correct_index":0}', '【八上·语文·第六单元 诗词五首】陶渊明《饮酒（其五）》写归隐之后心境的闲适淡远，「见」字尤见无意得之的自然。', 'easy', '第六单元 诗词五首', '饮酒（其五）', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_29', 'chinese', 8, 'choice', '「黑云压城城欲摧，甲光向日金鳞开」出自？', '["杜甫《春望》","杜牧《赤壁》","李清照《渔家傲》","李贺《雁门太守行》"]', '{"correct_index":3}', '【八上·语文·第六单元 诗词五首】李贺以浓烈色彩渲染战云压境的紧张气氛，是《雁门太守行》的首联。', 'normal', '第六单元 诗词五首', '雁门太守行', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_30', 'chinese', 8, 'choice', '《得道多助，失道寡助》开篇提出的中心论点是？', '["生于忧患，死于安乐","天时不如地利，地利不如人和","富贵不能淫","兼听则明"]', '{"correct_index":1}', '【八上·语文·第六单元 《孟子》三章】文章开篇即提出「天时不如地利，地利不如人和」，逐层论证后归结为「得道者多助，失道者寡助」。', 'easy', '第六单元 《孟子》三章', '得道多助，失道寡助', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_11', 'math', 8, 'choice', '直角三角形中两个锐角的关系是？', '["互余（和为 90°）","互补（和为 180°）","一定相等","无法确定"]', '{"correct_index":0}', '【八上·数学·第十三章 三角形】三角形内角和 180°，直角占去 90°，剩下两个锐角之和为 90°，即互余。', 'easy', '第十三章 三角形', '直角三角形的两锐角', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_12', 'math', 8, 'choice', '能把三角形分成面积相等的两部分的线段是？', '["高","角平分线","中线","任意一条线段"]', '{"correct_index":2}', '【八上·数学·第十三章 三角形】中线把对边平分，两个小三角形等底同高，面积相等；高只有在等腰等特殊情形才平分面积。', 'normal', '第十三章 三角形', '三角形的中线', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_13', 'math', 8, 'judge', '三角形具有不稳定性，稍微用力就会改变形状。', '["正确","错误"]', '{"correct_index":1}', '【八上·数学·第十三章 三角形】错误。三角形具有稳定性，三边长度确定后形状就固定了；四边形才具有不稳定性，自行车架、桥梁桁架正是利用三角形稳定性。', 'easy', '第十三章 三角形', '三角形的稳定性', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_14', 'math', 8, 'choice', '从三角形一个顶点向它的对边所在直线作垂线，顶点与垂足之间的线段叫？', '["中线","角平分线","垂直平分线","高"]', '{"correct_index":3}', '【八上·数学·第十三章 三角形】这条线段叫三角形的高；钝角三角形有两条高会落在对边的延长线上，作图时要先延长对边。', 'easy', '第十三章 三角形', '三角形的高', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_15', 'math', 8, 'judge', '两个三角形只要面积相等，就一定全等。', '["正确","错误"]', '{"correct_index":1}', '【八上·数学·第十四章 全等三角形】错误。全等要求形状与大小完全相同、能够完全重合；等底等高的三角形面积相等但形状可以差别很大。', 'easy', '第十四章 全等三角形', '全等的概念', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_16', 'math', 8, 'choice', '下列条件中，能判定两个三角形全等的是？', '["三个角分别相等（AAA）","两边及其中一边的对角（SSA）","两角及其夹边分别相等（ASA）","周长相等"]', '{"correct_index":2}', '【八上·数学·第十四章 全等三角形】可用 SSS、SAS、ASA、AAS 和直角三角形的 HL；AAA 只能判定相似，SSA 可能有两种形状，都不能判定全等。', 'easy', '第十四章 全等三角形', '全等的判定', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_17', 'math', 8, 'choice', '角平分线上的点具有的性质是？', '["到角的顶点距离相等","到角两边端点距离相等","把角分成两个直角","到角的两边距离相等"]', '{"correct_index":3}', '【八上·数学·第十四章 全等三角形】角平分线上的点到角的两边的距离相等；其逆定理也成立，可用于判定角平分线。注意「距离」指垂线段长度。', 'normal', '第十四章 全等三角形', '角平分线的性质', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_18', 'math', 8, 'judge', '线段垂直平分线上的点，到这条线段两个端点的距离相等。', '["正确","错误"]', '{"correct_index":0}', '【八上·数学·第十五章 轴对称】这是线段垂直平分线的性质定理；到线段两端点距离相等的点都在其垂直平分线上（逆定理）。', 'easy', '第十五章 轴对称', '垂直平分线的性质', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_19', 'math', 8, 'judge', '等腰三角形的「三线合一」指的是三条高互相重合。', '["正确","错误"]', '{"correct_index":1}', '【八上·数学·第十五章 轴对称】错误。三线合一指顶角的平分线、底边上的中线、底边上的高互相重合，是同一条线段，不是三条高。', 'easy', '第十五章 轴对称', '等腰三角形三线合一', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_20', 'math', 8, 'choice', '计算 (a³)² 的结果是？', '["a⁵","a⁶","a⁹","2a³"]', '{"correct_index":1}', '【八上·数学·第十六章 整式的乘法】幂的乘方，底数不变、指数相乘：(a³)² = a^(3×2) = a⁶。注意与同底数幂相乘 a³·a² = a⁵ 区分。', 'easy', '第十六章 整式的乘法', '幂的乘方', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_21', 'math', 8, 'choice', '计算 (2a)³ 的结果是？', '["2a³","6a³","8a","8a³"]', '{"correct_index":3}', '【八上·数学·第十六章 整式的乘法】积的乘方等于把每个因式分别乘方：(2a)³ = 2³ · a³ = 8a³。系数也要乘方是常见易错点。', 'normal', '第十六章 整式的乘法', '积的乘方', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_22', 'math', 8, 'choice', '计算 a⁵ ÷ a²（a ≠ 0）的结果是？', '["a³","a⁷","a¹⁰","a²⁵"]', '{"correct_index":0}', '【八上·数学·第十六章 整式的乘法】同底数幂相除，底数不变、指数相减：a⁵ ÷ a² = a^(5−2) = a³。', 'easy', '第十六章 整式的乘法', '同底数幂的除法', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_23', 'math', 8, 'choice', '计算 2x · 3x² 的结果是？', '["5x²","6x²","6x³","5x³"]', '{"correct_index":2}', '【八上·数学·第十六章 整式的乘法】系数相乘得 6，同底数幂 x · x² = x³，所以结果是 6x³。', 'easy', '第十六章 整式的乘法', '单项式乘单项式', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_24', 'math', 8, 'choice', '计算 (x + 2)² 的结果是？', '["x² + 4","x² + 4x + 4","x² + 2x + 4","x² − 4x + 4"]', '{"correct_index":1}', '【八上·数学·第十六章 整式的乘法】完全平方公式 (a+b)² = a² + 2ab + b²，故 (x+2)² = x² + 4x + 4，中间的 2ab 项不能漏。', 'easy', '第十六章 整式的乘法', '完全平方公式', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_25', 'math', 8, 'choice', '把 3x² + 6x 分解因式，结果是？', '["3(x² + 6x)","x(3x + 6)","3x(x + 2x)","3x(x + 2)"]', '{"correct_index":3}', '【八上·数学·第十七章 因式分解】先提公因式 3x，得 3x(x + 2)；x(3x + 6) 虽成立但括号内仍有公因式，分解不彻底。', 'normal', '第十七章 因式分解', '提公因式法', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_26', 'math', 8, 'choice', '把 x² + 6x + 9 分解因式，结果是？', '["(x + 3)²","(x − 3)²","(x + 9)(x + 1)","x(x + 6) + 9"]', '{"correct_index":0}', '【八上·数学·第十七章 因式分解】逆用完全平方公式：x² + 2·3·x + 3² = (x + 3)²。最后一项不是乘积形式，说明还没分解完。', 'normal', '第十七章 因式分解', '公式法：完全平方', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_27', 'math', 8, 'judge', '分式的分子与分母同时乘以 0，分式的值不变。', '["正确","错误"]', '{"correct_index":1}', '【八上·数学·第十八章 分式】错误。分式的基本性质要求分子分母同乘（或同除）同一个不等于 0 的整式；乘 0 会使分母为 0，分式无意义。', 'easy', '第十八章 分式', '分式的基本性质', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_28', 'math', 8, 'choice', '分式 (x − 1)/(x + 2) 的值为 0 时，x 应满足？', '["x = 1 或 x = −2","x = −2","x = 1","x = 0"]', '{"correct_index":2}', '【八上·数学·第十八章 分式】分式值为 0 需分子为 0 且分母不为 0：x − 1 = 0 得 x = 1，此时 x + 2 = 3 ≠ 0，符合要求。', 'normal', '第十八章 分式', '分式值为零的条件', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_29', 'math', 8, 'choice', '计算 2⁻² 的结果是？', '["−4","4","1/2","1/4"]', '{"correct_index":3}', '【八上·数学·第十八章 分式】负整数指数幂 a⁻ⁿ = 1/aⁿ（a ≠ 0），故 2⁻² = 1/2² = 1/4。', 'normal', '第十八章 分式', '负整数指数幂', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_30', 'math', 8, 'judge', '解分式方程求出未知数的值后，必须检验以排除增根。', '["正确","错误"]', '{"correct_index":0}', '【八上·数学·第十八章 分式】去分母时两边同乘可能为零的整式，会产生使最简公分母为 0 的增根，因此解分式方程必须验根。', 'easy', '第十八章 分式', '分式方程的验根', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_11', 'english', 8, 'choice', 'Unit 1：— Did you do ___ interesting during the holiday? — Yes, I visited a museum.', '["something","anything","nothing","everything"]', '{"correct_index":1}', '【八上·英语·Unit 1 Happy Holiday】疑问句中一般用 anything；something 多用于肯定句或表示请求、建议、期待肯定回答的疑问句。', 'normal', 'Unit 1 Happy Holiday', '不定代词 anything', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_12', 'english', 8, 'choice', 'Unit 1：The box is empty. There is ___ in it.', '["nothing","anything","something","everything"]', '{"correct_index":0}', '【八上·英语·Unit 1 Happy Holiday】empty 说明里面什么都没有，用 nothing；nothing 本身含否定意义，谓语用肯定式 is。', 'easy', 'Unit 1 Happy Holiday', '不定代词 nothing', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_13', 'english', 8, 'choice', 'Unit 1：— ___ did you go to Beijing? — By high-speed train.', '["Where","When","How","Why"]', '{"correct_index":2}', '【八上·英语·Unit 1 Happy Holiday】回答 By high-speed train 说的是出行方式，用 How 提问；Where 问地点、When 问时间。', 'easy', 'Unit 1 Happy Holiday', '特殊疑问词 How', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_14', 'english', 8, 'choice', 'Unit 2：___ you please take out the rubbish?', '["Must","Need","Should","Could"]', '{"correct_index":3}', '【八上·英语·Unit 2 Home Sweet Home】Could you please + 动词原形 是礼貌地提出请求的常用句式，比 Can you 更委婉。', 'easy', 'Unit 2 Home Sweet Home', 'Could you please 表请求', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_15', 'english', 8, 'choice', 'Unit 2：— Could I borrow your dictionary? — Sorry, you ___. I''m using it now.', '["can","can''t","could","must"]', '{"correct_index":1}', '【八上·英语·Unit 2 Home Sweet Home】委婉拒绝用 Sorry, you can''t；问句中 Could 只表委婉语气，回答不用 could 表许可。', 'normal', 'Unit 2 Home Sweet Home', '请求与应答', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_16', 'english', 8, 'choice', 'Unit 2：短语 do the dishes 的意思是？', '["洗碗","扫地","叠衣服","浇花"]', '{"correct_index":0}', '【八上·英语·Unit 2 Home Sweet Home】do the dishes 意为洗碗碟；同单元还有 take out the rubbish（倒垃圾）、sweep the floor（扫地）。', 'easy', 'Unit 2 Home Sweet Home', '家务劳动词汇', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_17', 'english', 8, 'judge', 'Unit 3：句子 Both Tom and Jack is interested in science. 语法正确。', '["正确","错误"]', '{"correct_index":1}', '【八上·英语·Unit 3 Same or Different?】错误。both...and... 连接两个主语时视为复数，谓语动词要用 are；both 也可作同位语放在复数主语后。', 'easy', 'Unit 3 Same or Different?', 'both 的用法', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_18', 'english', 8, 'choice', 'Unit 3：形容词 outgoing 的比较级形式是？', '["outgoinger","more outgoinger","more outgoing","most outgoing"]', '{"correct_index":2}', '【八上·英语·Unit 3 Same or Different?】多音节形容词在前面加 more 构成比较级，加 most 构成最高级，不能在词尾加 -er。', 'normal', 'Unit 3 Same or Different?', '多音节形容词比较级', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_19', 'english', 8, 'choice', 'Unit 3：Which is ___, the sun or the moon?', '["big","biggest","the biggest","bigger"]', '{"correct_index":3}', '【八上·英语·Unit 3 Same or Different?】两者之间比较用比较级 bigger；三者及以上、带 the 和比较范围时才用最高级。', 'easy', 'Unit 3 Same or Different?', '比较级与最高级辨析', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_20', 'english', 8, 'choice', 'Unit 4：The blue whale is the ___ animal in the world.', '["largest","larger","large","most large"]', '{"correct_index":0}', '【八上·英语·Unit 4 Amazing Plants and Animals】the + 最高级 + in the world 表示在全世界范围内最……，large 的最高级是 largest。', 'easy', 'Unit 4 Amazing Plants and Animals', '形容词最高级', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_21', 'english', 8, 'choice', 'Unit 4：one of the + 形容词最高级 后面应接哪种名词形式？', '["可数名词单数","不可数名词","可数名词复数","动词原形"]', '{"correct_index":2}', '【八上·英语·Unit 4 Amazing Plants and Animals】one of the + 最高级 + 可数名词复数，表示「最……的……之一」，谓语用单数：One of the biggest animals is the whale.', 'normal', 'Unit 4 Amazing Plants and Animals', 'one of the + 最高级', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_22', 'english', 8, 'choice', 'Unit 5：How ___ milk do we need for the cake?', '["many","much","long","often"]', '{"correct_index":1}', '【八上·英语·Unit 5 What a Delicious Meal!】milk 是不可数名词，用 How much 提问数量；How many 后接可数名词复数。', 'easy', 'Unit 5 What a Delicious Meal!', 'how much / how many', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_23', 'english', 8, 'choice', 'Unit 5：___ interesting the story is!', '["What","What a","How a","How"]', '{"correct_index":3}', '【八上·英语·Unit 5 What a Delicious Meal!】How + 形容词/副词 + 主语 + 谓语！；What 后要接名词（What an interesting story it is!）。', 'normal', 'Unit 5 What a Delicious Meal!', 'How 引导的感叹句', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_24', 'english', 8, 'choice', 'Unit 5：First, wash the fruit. ___, cut it into pieces. Finally, put them in a bowl.', '["Then","Because","Already","Also"]', '{"correct_index":0}', '【八上·英语·Unit 5 What a Delicious Meal!】描述制作步骤常用顺序副词 First → Then / Next → Finally，使过程清楚有序。', 'easy', 'Unit 5 What a Delicious Meal!', '顺序副词', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_25', 'english', 8, 'choice', 'Unit 6：— What are you going to ___ when you grow up? — A doctor.', '["do","have","be","make"]', '{"correct_index":2}', '【八上·英语·Unit 6 Plan for Yourself】回答是职业 A doctor，问「想成为什么」用 be going to be；be going to 后接动词原形。', 'easy', 'Unit 6 Plan for Yourself', 'be going to 与职业表达', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_26', 'english', 8, 'choice', 'Unit 6：She ___ going to take acting lessons next term.', '["am","is","are","be"]', '{"correct_index":1}', '【八上·英语·Unit 6 Plan for Yourself】主语 She 是第三人称单数，be 动词用 is；be going to 中的 be 要随主语变化。', 'easy', 'Unit 6 Plan for Yourself', 'be going to 的 be 动词', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_27', 'english', 8, 'choice', 'Unit 7：There ___ a robot show in our city next week.', '["was","is","are","will be"]', '{"correct_index":3}', '【八上·英语·Unit 7 When Tomorrow Comes】next week 表将来，there be 的将来式是 there will be（或 there is going to be）。', 'normal', 'Unit 7 When Tomorrow Comes', 'there will be', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_28', 'english', 8, 'judge', 'Unit 7：fewer 用来修饰不可数名词，less 用来修饰可数名词复数。', '["正确","错误"]', '{"correct_index":1}', '【八上·英语·Unit 7 When Tomorrow Comes】错误，正好说反了：fewer 修饰可数名词复数（fewer cars），less 修饰不可数名词（less pollution）。', 'normal', 'Unit 7 When Tomorrow Comes', 'more / less / fewer', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_29', 'english', 8, 'choice', 'Unit 8：— I have a bad cold. — You ___ see a doctor.', '["should","shouldn''t","needn''t","wouldn''t"]', '{"correct_index":0}', '【八上·英语·Unit 8 Let''s Communicate!】提建议用 should + 动词原形；shouldn''t 是劝阻，与「得了重感冒」的语境不符。', 'easy', 'Unit 8 Let''s Communicate!', 'should 提建议', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_30', 'english', 8, 'choice', 'Unit 8：— I''m sorry I broke your cup. — ___.', '["You''re welcome","Never mind","Of course","Congratulations"]', '{"correct_index":2}', '【八上·英语·Unit 8 Let''s Communicate!】对道歉的礼貌回应是 Never mind / It doesn''t matter；You''re welcome 用于回应感谢。', 'normal', 'Unit 8 Let''s Communicate!', '交际用语：回应道歉', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_11', 'physics', 8, 'choice', '在国际单位制中，长度的基本单位是？', '["厘米（cm）","米（m）","千米（km）","毫米（mm）"]', '{"correct_index":1}', '【八上·物理·第一章 机械运动】长度的基本单位是米（m），时间的基本单位是秒（s）；cm、km、mm 都是常用单位而非基本单位。', 'easy', '第一章 机械运动', '长度和时间的测量', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_12', 'physics', 8, 'choice', '1 m/s 等于多少 km/h？', '["0.36","1","3.6","36"]', '{"correct_index":2}', '【八上·物理·第一章 机械运动】1 m/s = 3.6 km/h；反过来 1 km/h = 1/3.6 m/s。单位换算是速度计算的高频易错点。', 'easy', '第一章 机械运动', '速度单位换算', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_13', 'physics', 8, 'choice', '坐在行驶汽车里的人觉得路旁的树木向后退，他所选的参照物是？', '["汽车","路旁的树木","地面","太阳"]', '{"correct_index":0}', '【八上·物理·第一章 机械运动】以汽车为参照物，路旁树木相对汽车向后运动；若以地面为参照物，树木是静止的。这说明运动和静止具有相对性。', 'normal', '第一章 机械运动', '参照物与运动的相对性', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_14', 'physics', 8, 'judge', '只要多次测量取平均值，就能把测量误差完全消除。', '["正确","错误"]', '{"correct_index":1}', '【八上·物理·第一章 机械运动】错误。误差不是错误，只能减小（如多次测量取平均值、选用精密仪器、改进方法），不能消除。', 'easy', '第一章 机械运动', '误差与错误', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_15', 'physics', 8, 'judge', '一切正在发声的物体都在振动。', '["正确","错误"]', '{"correct_index":0}', '【八上·物理·第二章 声现象】声音由物体振动产生：人说话靠声带振动、敲鼓靠鼓面振动；振动停止，发声也就停止（已发出的声音仍在介质中传播）。', 'easy', '第二章 声现象', '声音的产生', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_16', 'physics', 8, 'choice', '在 15℃ 的空气中，声音的传播速度约为？', '["3 × 10⁸ m/s","1500 m/s","34 m/s","340 m/s"]', '{"correct_index":3}', '【八上·物理·第二章 声现象】15℃ 空气中声速约 340 m/s；3 × 10⁸ m/s 是光在真空中的速度，声速一般固体 > 液体 > 气体。', 'easy', '第二章 声现象', '声速', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_17', 'physics', 8, 'choice', '「闻其声而知其人」主要依据声音的哪一个特性？', '["音调","音色","响度","声速"]', '{"correct_index":1}', '【八上·物理·第二章 声现象】音色由发声体的材料、结构决定，是辨别不同人、不同乐器的依据；音调看频率，响度看振幅。', 'normal', '第二章 声现象', '声音的特性：音色', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_18', 'physics', 8, 'choice', '音调的高低主要由发声体振动的什么决定？', '["振幅","材料","频率","距离发声体的远近"]', '{"correct_index":2}', '【八上·物理·第二章 声现象】频率越高音调越高、频率越低音调越低；振幅影响的是响度，距离也影响听到的响度。', 'easy', '第二章 声现象', '声音的特性：音调', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_19', 'physics', 8, 'choice', '声呐探测海底、B 超检查身体，主要利用了声音能够？', '["传递信息","在真空中传播","产生色散","改变物体的温度"]', '{"correct_index":0}', '【八上·物理·第二章 声现象】回声定位与 B 超是利用声传递信息；超声波清洗、超声波碎石则利用声传递能量。', 'normal', '第二章 声现象', '声的利用', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_20', 'physics', 8, 'judge', '用温度计测液体温度时，玻璃泡可以碰到容器底和容器壁。', '["正确","错误"]', '{"correct_index":1}', '【八上·物理·第三章 物态变化】错误。玻璃泡要全部浸入被测液体，且不能碰容器底和壁，否则测到的是容器温度；读数时玻璃泡不能离开液体，视线要与液柱上表面相平。', 'easy', '第三章 物态变化', '温度计的使用', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_21', 'physics', 8, 'choice', '冰变成水的过程属于哪种物态变化？', '["液化","凝固","熔化","升华"]', '{"correct_index":2}', '【八上·物理·第三章 物态变化】固态变液态叫熔化，需要吸热；反过来水结冰是凝固，要放热。晶体熔化时吸热但温度保持在熔点不变。', 'easy', '第三章 物态变化', '熔化与凝固', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_22', 'physics', 8, 'choice', '夏天从冰箱取出的饮料瓶外壁出现小水珠，属于哪种物态变化？', '["熔化","汽化","升华","液化"]', '{"correct_index":3}', '【八上·物理·第三章 物态变化】空气中的水蒸气遇到冷的瓶壁放热液化成小水珠；水蒸气是气态，液化是气态变液态。', 'easy', '第三章 物态变化', '液化', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_23', 'physics', 8, 'choice', '衣柜里的樟脑丸放久了变小，属于哪种物态变化？', '["升华","凝华","液化","熔化"]', '{"correct_index":0}', '【八上·物理·第三章 物态变化】固态直接变成气态叫升华，需要吸热；气态直接变成固态叫凝华（如霜、雾凇的形成），凝华放热。', 'normal', '第三章 物态变化', '升华与凝华', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_24', 'physics', 8, 'judge', '蒸发只能在液体达到沸点时发生，并在液体表面和内部同时进行。', '["正确","错误"]', '{"correct_index":1}', '【八上·物理·第三章 物态变化】错误，这描述的是沸腾。蒸发在任何温度下都能发生，且只在液体表面缓慢进行；两者都属于汽化、都要吸热。', 'normal', '第三章 物态变化', '蒸发与沸腾', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_25', 'physics', 8, 'choice', '影子、小孔成像、日食等现象说明光在同种均匀介质中？', '["沿曲线传播","一定会发生偏折","沿直线传播","只能在真空中传播"]', '{"correct_index":2}', '【八上·物理·第四章 光现象】光在同种均匀介质中沿直线传播，遇到不透明物体便形成影子；小孔成像成的也是倒立的实像。', 'easy', '第四章 光现象', '光的直线传播', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_26', 'physics', 8, 'choice', '在光的反射现象中，反射角与入射角的关系是？', '["反射角等于入射角","反射角大于入射角","反射角小于入射角","两者之和恒为 90°"]', '{"correct_index":0}', '【八上·物理·第四章 光现象】反射定律：反射光线、入射光线和法线在同一平面内，反射光线与入射光线分居法线两侧，反射角等于入射角。', 'easy', '第四章 光现象', '光的反射定律', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_27', 'physics', 8, 'choice', '能从各个方向看到本身不发光的物体，是因为光在其表面发生了？', '["镜面反射","折射","色散","漫反射"]', '{"correct_index":3}', '【八上·物理·第四章 光现象】粗糙表面把平行入射光反射向各个方向即漫反射；漫反射同样遵守光的反射定律。', 'easy', '第四章 光现象', '镜面反射与漫反射', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_28', 'physics', 8, 'choice', '白光通过三棱镜分解成各种颜色的光，这一现象叫？', '["光的反射","光的色散","小孔成像","光的直线传播"]', '{"correct_index":1}', '【八上·物理·第四章 光现象】色散说明白光是由各种色光混合而成的，本质是不同颜色的光在玻璃中折射程度不同；彩虹也是色散现象。', 'easy', '第四章 光现象', '光的色散', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_29', 'physics', 8, 'choice', '用放大镜观察邮票时，看到的像是？', '["倒立、缩小的实像","倒立、放大的实像","正立、放大的虚像","正立、等大的虚像"]', '{"correct_index":2}', '【八上·物理·第五章 透镜及其应用】物距小于焦距（u < f）时，凸透镜成正立、放大的虚像，应用是放大镜；虚像不能用光屏承接。', 'easy', '第五章 透镜及其应用', '凸透镜成像：放大镜', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_30', 'physics', 8, 'choice', '密度的定义式是？', '["ρ = m / V","ρ = V / m","ρ = m × V","ρ = m + V"]', '{"correct_index":0}', '【八上·物理·第六章 质量与密度】密度等于质量与体积之比 ρ = m/V，常用单位 kg/m³ 与 g/cm³（1 g/cm³ = 1 × 10³ kg/m³）。密度是物质的特性，可用于鉴别物质。', 'easy', '第六章 质量与密度', '密度的定义', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_31', 'chinese', 8, 'choice', '「树树皆秋色」的下一句是？', '["长河落日圆","江入大荒流","山山唯落晖","芳草萋萋鹦鹉洲"]', '{"correct_index":2}', '【八上·语文·第三单元 唐诗五首】出自王绩《野望》颔联「树树皆秋色，山山唯落晖」，写秋日山野的静穆苍茫，是默写高频句。', 'normal', '第三单元 唐诗五首', '名句默写：野望', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_32', 'chinese', 8, 'choice', '「月下飞天镜，云生结海楼」出自？', '["李白《渡荆门送别》","王维《使至塞上》","崔颢《黄鹤楼》","白居易《钱塘湖春行》"]', '{"correct_index":0}', '【八上·语文·第三单元 唐诗五首】出自李白《渡荆门送别》，以水中月影如镜、云气如海市蜃楼写初出荆门所见，想象奇特。', 'normal', '第三单元 唐诗五首', '名句默写：渡荆门送别', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_33', 'chinese', 8, 'choice', '对「大漠孤烟直，长河落日圆」的赏析，最恰当的一项是？', '["用比喻写边塞将士的思乡之情","以极简的线条与几何感勾勒出边塞的辽阔苍茫","借落日抒发被贬之后的失意","用工整对偶写江南水乡的秀美"]', '{"correct_index":1}', '【八上·语文·第三单元 唐诗五首】王国维称此联为「千古壮观」，「直」「圆」以最简练的线条勾出大漠的辽阔与苍茫，被赞为「诗中有画」。', 'normal', '第三单元 唐诗五首', '诗歌赏析：使至塞上', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_34', 'chinese', 8, 'choice', '《三峡》「略无阙处」中「阙」的意思是？', '["宫殿","缺点","停止","通「缺」，指缺口、中断"]', '{"correct_index":3}', '【八上·语文·第三单元 山水小品】「阙」通「缺」，「略无阙处」写山势连绵、没有中断的地方。通假字是文言文阅读的必考点。', 'hard', '第三单元 山水小品', '文言实词：通假字', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_35', 'chinese', 8, 'choice', '《三峡》「虽乘奔御风，不以疾也」中的「奔」指？', '["飞奔的马","奔跑的人","奔驰的车","湍急的水流"]', '{"correct_index":0}', '【八上·语文·第三单元 山水小品】「奔」是动词活用为名词，指飞奔的马；全句说即使骑快马、驾着风，也不如江水流得快。', 'normal', '第三单元 山水小品', '文言实词：词类活用', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_36', 'chinese', 8, 'choice', '《记承天寺夜游》「但少闲人如吾两人者耳」中的「但」意思是？', '["但是","只要","只是","然而"]', '{"correct_index":2}', '【八上·语文·第三单元 山水小品】文言里「但」多作「只是、仅仅」讲，不作转折连词；「闲人」兼含自嘲与自得，是全篇情感的落点。', 'normal', '第三单元 山水小品', '文言虚词：但', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_37', 'chinese', 8, 'choice', '《三峡》「自非亭午夜分，不见曦月」中的「曦」指？', '["月光","日光，这里指太阳","云彩","清晨"]', '{"correct_index":1}', '【八上·语文·第三单元 山水小品】「曦」本义为日光，此处代指太阳；「自非」是「如果不是」。全句从侧面写两岸山高峡窄。', 'normal', '第三单元 山水小品', '文言实词：曦', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_38', 'chinese', 8, 'choice', '《周亚夫军细柳》「军细柳」中「军」的用法是？', '["名词，军队","名词，军营","形容词，军事的","名词作动词，驻军、驻扎"]', '{"correct_index":3}', '【八上·语文·第六单元 古文】「军细柳」即「驻军于细柳」，名词活用作动词；同类还有「介胄之士不拜」中「介胄」活用为「披甲戴盔」。', 'hard', '第六单元 古文', '文言实词：词类活用', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_39', 'chinese', 8, 'choice', '《愚公移山》「寒暑易节，始一反焉」中的「反」？', '["通「返」，往返一次","通「贩」，做买卖","副词，反而","动词，反抗"]', '{"correct_index":0}', '【八上·语文·第六单元 古文】「反」通「返」，全句说冬夏换季才往返一趟，极言路途遥远、移山之难，反衬愚公的坚持。', 'hard', '第六单元 古文', '文言实词：通假字', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_40', 'chinese', 8, 'choice', '「故天将降大任于是人也」的下一句是？', '["必先劳其筋骨","必先饿其体肤","必先苦其心志","必先空乏其身"]', '{"correct_index":2}', '【八上·语文·第六单元 《孟子》三章】出自《生于忧患，死于安乐》，原句为「必先苦其心志，劳其筋骨，饿其体肤，空乏其身」，顺序是默写易错点。', 'easy', '第六单元 《孟子》三章', '名句默写：生于忧患，死于安乐', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_41', 'chinese', 8, 'choice', '下列句子中没有语病的一项是？', '["通过这次活动，使我明白了团结的重要。","为了防止类似事故再次发生，学校加强了安全教育。","能否养成良好习惯，是取得进步的关键。","我们要尽量避免不犯同样的错误。"]', '{"correct_index":1}', '【八上·语文·综合性学习 语言运用】A 缺主语（删「通过」或「使」）；C 两面对一面（「能否」与「关键」不对应）；D 否定不当（「避免不犯」等于要犯）。B 表述完整。', 'hard', '综合性学习 语言运用', '病句辨析', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_42', 'chinese', 8, 'choice', '下列句中成语使用恰当的一项是？', '["他做题总是粗心大意，真是相得益彰。","这篇作文文不加点，写得乱七八糟。","面对险情，他首当其冲冲了上去。","这部纪录片旁征博引，令人信服。"]', '{"correct_index":3}', '【八上·语文·综合性学习 语言运用】相得益彰指两者互相配合、更显长处；文不加点是形容才思敏捷、一气呵成；首当其冲指最先受到攻击或遭遇灾难，常被误用为「冲在前面」。', 'hard', '综合性学习 语言运用', '成语运用辨析', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_43', 'chinese', 8, 'choice', '给这则消息拟标题最恰当的是：「11月5日，我市第32届青少年科技创新大赛在市科技馆落幕，全市86所学校的420件作品参赛，32项发明获一等奖。」', '["我市青少年科技创新大赛落幕","市科技馆举办展览","420件作品参赛","32项发明获一等奖"]', '{"correct_index":0}', '【八上·语文·第一单元 活动·探究】新闻标题要概括「谁 + 做了什么」这一核心事实，A 完整点明事件；C、D 只截取数据，B 主体与事实都不准确。', 'normal', '第一单元 活动·探究', '拟写新闻标题', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_44', 'chinese', 8, 'choice', '《中国石拱桥》「赵州桥修建于公元605年左右」中的「左右」能否删去？', '["能，删去后更简洁","能，说明文不必用修饰词","不能，「左右」表约数，删去就成了确指，未必符合史实，正体现说明文语言的准确严密","不能，删去后句子不通顺"]', '{"correct_index":2}', '【八上·语文·第五单元 说明文】限制性词语能否删去，是说明文语言题的固定考法：先表态「不能」，再说删后语义变化，最后点出「体现说明文语言的准确性」。', 'hard', '第五单元 说明文', '说明文语言的准确性', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_45', 'chinese', 8, 'choice', '《中国石拱桥》先总说中国石拱桥的特点，再举赵州桥、卢沟桥具体说明，采用的说明顺序是？', '["时间顺序","逻辑顺序（由一般到个别）","空间顺序","程序顺序"]', '{"correct_index":1}', '【八上·语文·第五单元 说明文】由概括到具体、由一般到个别属于逻辑顺序；按朝代先后介绍桥梁才是时间顺序，二者常在同一篇中配合使用。', 'normal', '第五单元 说明文', '说明顺序：逻辑顺序', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_46', 'chinese', 8, 'choice', '《红星照耀中国》在文体上属于？', '["长篇小说","散文集","神话故事","纪实作品（报告文学）"]', '{"correct_index":3}', '【八上·语文·第二单元 纪实作品阅读】它是斯诺实地采访后写成的纪实作品，人名、事件、数据都要求真实，阅读时要「用事实说话」并体会作者的立场。', 'easy', '第二单元 传记与回忆性散文', '纪实作品阅读', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_47', 'chinese', 8, 'choice', '《红岩》中在狱中绣红旗、面对酷刑坚贞不屈的女性形象是？', '["江姐（江竹筠）","小萝卜头","双枪老太婆","孙明霞"]', '{"correct_index":0}', '【八上·语文·第四单元 整本书阅读】江姐得知新中国成立的消息后与狱友绣红旗，受尽酷刑仍不泄密，是《红岩》最典型的英雄形象之一。', 'normal', '第四单元 散文', '《红岩》人物形象', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_48', 'chinese', 8, 'choice', '「感时花溅泪，恨别鸟惊心」主要表达的情感是？', '["归隐田园的闲适","对友人的依依惜别","忧国伤时、思念家人","建功立业的豪情"]', '{"correct_index":2}', '【八上·语文·第六单元 诗词五首】出自杜甫《春望》，以花鸟之「乐景」反衬哀情，写安史之乱中长安沦陷后的忧国与思家。', 'normal', '第六单元 诗词五首', '诗歌情感：春望', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_49', 'chinese', 8, 'choice', '关于律诗，下列说法正确的一项是？', '["律诗共八句，四联依次是首联、颈联、颔联、尾联","律诗一般八句，颔联与颈联要求对仗","律诗不要求押韵","律诗每句字数可以不同"]', '{"correct_index":1}', '【八上·语文·第三单元 唐诗五首】律诗八句四联，依次为首联、颔联、颈联、尾联；中间两联须对仗，全篇押平声韵且一韵到底，每句五言或七言字数固定。', 'normal', '第三单元 唐诗五首', '律诗常识', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_chinese_50', 'chinese', 8, 'choice', '《得道多助，失道寡助》的主要论证思路是？', '["先摆结论，再举例反驳","通篇使用比喻论证","以人物对话层层展开","由攻城不胜推出「地利不如人和」，再推及治国，逐层深入"]', '{"correct_index":3}', '【八上·语文·第六单元 《孟子》三章】文章先以攻城、守城两例分别论证「天时不如地利」「地利不如人和」，再由战争推及治国得出「得道多助」，层层递进、气势充沛。', 'hard', '第六单元 《孟子》三章', '论证思路', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_31', 'math', 8, 'choice', '三角形两边长分别为 3 和 7，第三边长为偶数，则第三边的长可能是？', '["4","6","8","6 或 8"]', '{"correct_index":3}', '【八上·数学·第十三章 三角形】由三边关系得 7 − 3 < x < 7 + 3，即 4 < x < 10，其中偶数为 6 和 8，两个都符合，不能只取一个。', 'hard', '第十三章 三角形', '三边关系与分类讨论', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_32', 'math', 8, 'choice', '三角形一个内角为 40°，另两个内角之差为 20°，则其中较大的角是？', '["60°","70°","80°","100°"]', '{"correct_index":2}', '【八上·数学·第十三章 三角形】另两角之和为 180° − 40° = 140°，设较大者为 x，则 x + (x − 20°) = 140°，解得 x = 80°。', 'normal', '第十三章 三角形', '内角和与方程思想', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_33', 'math', 8, 'choice', '若三角形某个外角小于与它相邻的内角，则这个三角形一定是？', '["锐角三角形","钝角三角形","直角三角形","等腰三角形"]', '{"correct_index":1}', '【八上·数学·第十三章 三角形】外角与相邻内角互补，和为 180°；外角小于内角说明该内角大于 90°，所以一定是钝角三角形。', 'hard', '第十三章 三角形', '外角与三角形形状', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_34', 'math', 8, 'choice', '已知 AB = DE、∠B = ∠E，要用 SAS 判定 △ABC ≌ △DEF，还需补充的条件是？', '["BC = EF","AC = DF","∠A = ∠D","∠C = ∠F"]', '{"correct_index":0}', '【八上·数学·第十四章 全等三角形】SAS 要求两边及其夹角；已知 AB 与 ∠B，另一条夹边必须是 BC，对应 EF。补 ∠A 会变成 ASA，补 AC 则是 SSA。', 'normal', '第十四章 全等三角形', 'SAS 判定的条件补充', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_35', 'math', 8, 'choice', '点 P 在 ∠AOB 的平分线上，它到边 OA 的距离是 3 cm，则它到边 OB 的距离是？', '["1.5 cm","6 cm","3 cm","无法确定"]', '{"correct_index":2}', '【八上·数学·第十四章 全等三角形】角平分线上的点到角两边的距离相等，所以也是 3 cm；注意「距离」指垂线段长度，不是到顶点的长度。', 'easy', '第十四章 全等三角形', '角平分线性质应用', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_36', 'math', 8, 'choice', '△ABC 中，AB 的垂直平分线交 AC 于点 D。若 AD = 5，则 BD = ？', '["2.5","5","10","无法确定"]', '{"correct_index":1}', '【八上·数学·第十五章 轴对称】垂直平分线上的点到线段两端点距离相等，D 在 AB 的垂直平分线上，故 BD = AD = 5。这类题常与三角形周长结合。', 'normal', '第十五章 轴对称', '垂直平分线性质应用', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_37', 'math', 8, 'choice', '等腰三角形的两边长分别为 4 和 9，则它的周长是？', '["17","17 或 22","26","22"]', '{"correct_index":3}', '【八上·数学·第十五章 轴对称】若 4 为腰则 4 + 4 < 9，不满足三边关系；故 9 必为腰、4 为底，周长 = 9 + 9 + 4 = 22。分类后一定要用三边关系检验。', 'hard', '第十五章 轴对称', '等腰三角形边长的分类讨论', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_38', 'math', 8, 'choice', '等腰三角形的一个内角是 70°，则它的顶角可能是？', '["40° 或 70°","只能是 40°","只能是 70°","55°"]', '{"correct_index":0}', '【八上·数学·第十五章 轴对称】分两种：70° 本身是顶角，顶角为 70°；70° 是底角，则顶角 = 180° − 70° × 2 = 40°。锐角作底角或顶角都成立。', 'hard', '第十五章 轴对称', '等腰三角形角的分类讨论', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_39', 'math', 8, 'choice', '已知 a + b = 5，ab = 3，则 a² + b² 的值是？', '["16","22","19","25"]', '{"correct_index":2}', '【八上·数学·第十六章 整式的乘法】由 (a+b)² = a² + 2ab + b² 得 a² + b² = (a+b)² − 2ab = 25 − 6 = 19。完全平方公式的整体代换是高频题型。', 'normal', '第十六章 整式的乘法', '完全平方公式变形求值', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_40', 'math', 8, 'choice', '利用乘法公式计算 2026² − 2025 × 2027 的结果是？', '["0","1","2026","4051"]', '{"correct_index":1}', '【八上·数学·第十六章 整式的乘法】2025 × 2027 = (2026 − 1)(2026 + 1) = 2026² − 1，所以原式 = 2026² − (2026² − 1) = 1。', 'hard', '第十六章 整式的乘法', '平方差公式的灵活运用', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_41', 'math', 8, 'choice', '已知 aᵐ = 2，aⁿ = 3，则 aᵐ⁺ⁿ 的值是？', '["5","8","9","6"]', '{"correct_index":3}', '【八上·数学·第十六章 整式的乘法】同底数幂相乘、指数相加，反过来 aᵐ⁺ⁿ = aᵐ · aⁿ = 2 × 3 = 6；不要误算成 2 + 3。', 'easy', '第十六章 整式的乘法', '同底数幂乘法的逆用', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_42', 'math', 8, 'choice', '把 x³ − 4x 分解因式，结果是？', '["x(x + 2)(x − 2)","x(x − 2)²","(x² − 4)(x + 4)","x(x² − 4)，已经分解彻底"]', '{"correct_index":0}', '【八上·数学·第十七章 因式分解】先提公因式 x 得 x(x² − 4)，再用平方差公式得 x(x+2)(x−2)；停在 x(x²−4) 属于分解不彻底。', 'normal', '第十七章 因式分解', '提公因式与公式法综合', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_43', 'math', 8, 'choice', '把 x² − 5x + 6 分解因式，结果是？', '["(x − 1)(x − 6)","(x + 2)(x + 3)","(x − 2)(x − 3)","(x + 1)(x − 6)"]', '{"correct_index":2}', '【八上·数学·第十七章 因式分解】找两个数使乘积为 6、和为 −5，即 −2 与 −3，故为 (x − 2)(x − 3)；可用整式乘法展开验算。', 'normal', '第十七章 因式分解', '二次三项式的分解', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_44', 'math', 8, 'choice', '化简 (a² − 1)/(a + 1)（a ≠ −1）的结果是？', '["a + 1","a − 1","a² + 1","1 − a"]', '{"correct_index":1}', '【八上·数学·第十八章 分式】分子用平方差公式分解为 (a+1)(a−1)，再与分母约去公因式 (a+1)，得 a − 1。约分前必须先分解因式。', 'normal', '第十八章 分式', '分式的约分化简', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_45', 'math', 8, 'choice', '分式方程 3/x = 2/(x − 1) 的解是？', '["x = 1","x = 2","x = −3","x = 3"]', '{"correct_index":3}', '【八上·数学·第十八章 分式】两边同乘 x(x − 1) 得 3(x − 1) = 2x，解得 x = 3；代入最简公分母不为 0，是原方程的解。', 'hard', '第十八章 分式', '分式方程的解法', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_46', 'math', 8, 'choice', '若关于 x 的方程 (x + m)/(x − 2) = 3 有增根，则 m 的值是？', '["−2","0","2","6"]', '{"correct_index":0}', '【八上·数学·第十八章 分式】增根只能是使分母为 0 的 x = 2；去分母得 x + m = 3(x − 2)，把 x = 2 代入得 2 + m = 0，故 m = −2。', 'hard', '第十八章 分式', '由增根求参数', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_47', 'math', 8, 'choice', '计算 (−2)⁰ + 2⁻¹ 的结果是？', '["−3/2","1/2","3/2","2"]', '{"correct_index":2}', '【八上·数学·第十八章 分式】非零数的零次幂等于 1，2⁻¹ = 1/2，所以结果是 1 + 1/2 = 3/2。', 'normal', '第十八章 分式', '零指数幂与负整数指数幂', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_48', 'math', 8, 'choice', '若分式 (x² − 4)/(x − 2) 的值为 0，则 x = ？', '["2","−2 或 2","0","−2"]', '{"correct_index":3}', '【八上·数学·第十八章 分式】由分子 x² − 4 = 0 得 x = ±2，但 x = 2 会使分母为 0，必须舍去，故只剩 x = −2。「分子为零且分母不为零」两个条件缺一不可。', 'hard', '第十八章 分式', '分式值为零的易错点', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_49', 'math', 8, 'choice', '「将军饮马」问题中，把直线同侧两点之一作关于直线的对称点再连线求最短路径，依据的原理是？', '["垂线段最短","两点之间，线段最短","三角形两边之和大于第三边","轴对称图形全等"]', '{"correct_index":1}', '【八上·数学·第十五章 轴对称】利用轴对称把折线转化为直线段，再由「两点之间线段最短」确定取点位置；对称只负责等长转化，最短依据仍是线段公理。', 'hard', '第十五章 轴对称', '最短路径问题', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_math_50', 'math', 8, 'choice', '一个多边形的内角和是 1080°，则它的边数是？', '["8","6","10","12"]', '{"correct_index":0}', '【八上·数学·第十三章 三角形】n 边形内角和为 (n − 2) × 180°，令 (n − 2) × 180° = 1080° 解得 n = 8；任意多边形外角和恒为 360°。', 'normal', '第十三章 三角形', '多边形内角和', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_31', 'english', 8, 'choice', 'Unit 1：— Where ___ you last weekend? — I ___ at home.', '["are; am","were; am","were; was","was; were"]', '{"correct_index":2}', '【八上·英语·Unit 1 Happy Holiday】last weekend 是过去时间，两空都用一般过去时：you 配 were，I 配 was。be 动词过去式是假期话题的必考点。', 'normal', 'Unit 1 Happy Holiday', '一般过去时 be 动词', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_32', 'english', 8, 'choice', 'Unit 1：Everything ___ ready for the trip. Let''s go!', '["is","are","were","be"]', '{"correct_index":0}', '【八上·英语·Unit 1 Happy Holiday】something / anything / everything 等复合不定代词作主语时视为单数，谓语用 is；且本句说的是现在的状态。', 'easy', 'Unit 1 Happy Holiday', '复合不定代词作主语', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_33', 'english', 8, 'choice', 'Unit 1：I have ___ to tell you. Listen carefully.', '["important something","important anything","anything important","something important"]', '{"correct_index":3}', '【八上·英语·Unit 1 Happy Holiday】形容词修饰复合不定代词必须后置：something important；肯定句用 something，疑问句和否定句才常用 anything。', 'normal', 'Unit 1 Happy Holiday', '不定代词的修饰语后置', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_34', 'english', 8, 'choice', 'Unit 2：Could you please ___ the bed before you leave?', '["do","make","take","get"]', '{"correct_index":1}', '【八上·英语·Unit 2 Home Sweet Home】整理床铺的固定搭配是 make the bed；做家务用 do chores / do the dishes，搭配不能混用。', 'easy', 'Unit 2 Home Sweet Home', '家务短语 make the bed', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_35', 'english', 8, 'choice', 'Unit 2：You can ___ this book for two weeks, but you mustn''t lend it to others.', '["borrow","lend","keep","buy"]', '{"correct_index":2}', '【八上·英语·Unit 2 Home Sweet Home】for two weeks 是一段时间，必须搭配延续性动词 keep；borrow / lend 都是瞬间动作，不能与一段时间连用。', 'hard', 'Unit 2 Home Sweet Home', '延续性动词 keep', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_36', 'english', 8, 'choice', 'Unit 3：This box is ___ heavier than that one.', '["much","very","so","too"]', '{"correct_index":0}', '【八上·英语·Unit 3 Same or Different?】比较级可用 much / a lot / even / far 修饰，但不能用 very；very 只修饰原级。', 'normal', 'Unit 3 Same or Different?', '比较级的修饰语 much', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_37', 'english', 8, 'choice', 'Unit 3：The more you read, ___ you will know.', '["the much","more","the most","the more"]', '{"correct_index":3}', '【八上·英语·Unit 3 Same or Different?】「the + 比较级…, the + 比较级…」表示「越……就越……」，两个分句都要带 the 和比较级。', 'hard', 'Unit 3 Same or Different?', 'the + 比较级, the + 比较级', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_38', 'english', 8, 'choice', 'Unit 3：Tom is taller than ___ student in his class.', '["any","any other","other","the other"]', '{"correct_index":1}', '【八上·英语·Unit 3 Same or Different?】同一范围内相比要用 any other + 单数名词，把自己排除在外；漏掉 other 会变成「比自己还高」的逻辑错误。', 'hard', 'Unit 3 Same or Different?', 'any other + 单数表最高级', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_39', 'english', 8, 'choice', 'Unit 4：Which runs ___, a horse, a dog or a rabbit?', '["fast","faster","(the) fastest","more fast"]', '{"correct_index":2}', '【八上·英语·Unit 4 Amazing Plants and Animals】三者比较用最高级 fastest；两者比较才用 faster。fast 是单音节词，直接加 -est。', 'normal', 'Unit 4 Amazing Plants and Animals', '三者比较用最高级', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_40', 'english', 8, 'choice', 'Unit 4：The Yangtze River is ___ river in China.', '["the longest","longest","longer","the longer"]', '{"correct_index":0}', '【八上·英语·Unit 4 Amazing Plants and Animals】in China 给出比较范围，形容词最高级前通常要加 the；longer 是比较级，不能单独用于三者以上范围。', 'easy', 'Unit 4 Amazing Plants and Animals', '最高级与比较范围', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_41', 'english', 8, 'choice', 'Unit 5：___ bad weather it is! We can''t go hiking.', '["What a","What","How","How a"]', '{"correct_index":1}', '【八上·英语·Unit 5 What a Delicious Meal!】weather 是不可数名词，What 后不能加 a/an；结构为 What + 形容词 + 不可数名词 + 主语 + 谓语！', 'hard', 'Unit 5 What a Delicious Meal!', 'What 感叹句与不可数名词', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_42', 'english', 8, 'choice', 'Unit 5：We need two ___ of bread for breakfast.', '["piece","slice","cup","pieces"]', '{"correct_index":3}', '【八上·英语·Unit 5 What a Delicious Meal!】不可数名词要借「数词 + 量词复数 + of」计量：two pieces of bread；two 后面的量词必须用复数。', 'normal', 'Unit 5 What a Delicious Meal!', '不可数名词的量化', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_43', 'english', 8, 'choice', 'Unit 5：___ too much salt to the soup, please.', '["Don''t add","Not add","No add","Doesn''t add"]', '{"correct_index":0}', '【八上·英语·Unit 5 What a Delicious Meal!】祈使句以动词原形开头，否定式一律在句首加 Don''t；描述制作步骤时祈使句非常常见。', 'normal', 'Unit 5 What a Delicious Meal!', '祈使句的否定式', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_44', 'english', 8, 'choice', 'Unit 6：Look at the black clouds! It ___ rain soon.', '["will","rains","is going to","rained"]', '{"correct_index":2}', '【八上·英语·Unit 6 Plan for Yourself】有眼前迹象表明即将发生时用 be going to；单纯的将来预测或临时决定多用 will。', 'hard', 'Unit 6 Plan for Yourself', 'be going to 与 will 辨析', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_45', 'english', 8, 'choice', 'Unit 6：There ___ a class meeting tomorrow afternoon.', '["will have","is going to be","is going to have","will has"]', '{"correct_index":1}', '【八上·英语·Unit 6 Plan for Yourself】there be 句型的将来式是 there will be / there is going to be，绝不能写成 there will have（there be 不与 have 混用）。', 'normal', 'Unit 6 Plan for Yourself', 'there be 的将来式', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_46', 'english', 8, 'choice', 'Unit 7：I hope there will be ___ pollution in the future.', '["fewer","many","more","less"]', '{"correct_index":3}', '【八上·英语·Unit 7 When Tomorrow Comes】pollution 是不可数名词，「更少」用 less；fewer 只能修饰可数名词复数。', 'easy', 'Unit 7 When Tomorrow Comes', 'less 修饰不可数名词', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_47', 'english', 8, 'choice', 'Unit 7：With robots helping at home, people will have ___ free time.', '["more","less","fewer","little"]', '{"correct_index":0}', '【八上·英语·Unit 7 When Tomorrow Comes】机器人分担家务，空闲时间会「更多」，用 more；free time 是不可数名词，不能用 fewer。', 'normal', 'Unit 7 When Tomorrow Comes', 'more / less / fewer 辨析', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_48', 'english', 8, 'choice', 'Unit 8：If he ___ hard, he will pass the exam.', '["studied","will study","studies","is studying"]', '{"correct_index":2}', '【八上·英语·Unit 8 Let''s Communicate!】主句用一般将来时，if 引导的条件状语从句要用一般现在时表将来（主将从现），主语 he 后动词加 -es。', 'normal', 'Unit 8 Let''s Communicate!', 'if 从句主将从现', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_49', 'english', 8, 'choice', 'Unit 8：— Could you please help me carry the box? — ___', '["Yes, I could","Sure, no problem","No, I couldn''t","You''re welcome"]', '{"correct_index":1}', '【八上·英语·Unit 8 Let''s Communicate!】问句里 Could 只表委婉，答语不用 could；爽快答应可说 Sure, no problem / Of course。', 'easy', 'Unit 8 Let''s Communicate!', '请求的礼貌应答', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_english_50', 'english', 8, 'choice', 'Unit 8：Why not ___ a walk after dinner?', '["taking","to take","takes","take"]', '{"correct_index":3}', '【八上·英语·Unit 8 Let''s Communicate!】Why not + 动词原形 表示提建议，同义句型是 Why don''t you + 动词原形 / How about + 动名词。', 'normal', 'Unit 8 Let''s Communicate!', '提建议句型 Why not + 原形', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_31', 'physics', 8, 'choice', '一辆汽车 2 h 行驶 144 km，它的平均速度合多少 m/s？', '["72 m/s","36 m/s","20 m/s","10 m/s"]', '{"correct_index":2}', '【八上·物理·第一章 机械运动】v = s/t = 144 km ÷ 2 h = 72 km/h，再按 1 m/s = 3.6 km/h 换算得 72 ÷ 3.6 = 20 m/s。', 'normal', '第一章 机械运动', '速度计算与单位换算', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_32', 'physics', 8, 'choice', '在路程—时间（s-t）图像中，匀速直线运动对应的图线是？', '["一条过原点的倾斜直线","一条平行于时间轴的水平直线","一条抛物线","一条折线"]', '{"correct_index":0}', '【八上·物理·第一章 机械运动】s 与 t 成正比，图线是过原点的倾斜直线，斜率代表速度；水平直线表示静止，斜率越大速度越大。', 'normal', '第一章 机械运动', 's-t 图像', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_33', 'physics', 8, 'choice', '某人前 100 m 用时 10 s，后 100 m 用时 20 s，则全程的平均速度约为？', '["10 m/s","7.5 m/s","5 m/s","6.7 m/s"]', '{"correct_index":3}', '【八上·物理·第一章 机械运动】平均速度必须用总路程除以总时间：200 m ÷ 30 s ≈ 6.7 m/s，绝不能把两段速度直接取算术平均。', 'hard', '第一章 机械运动', '平均速度的计算', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_34', 'physics', 8, 'choice', '空中加油时，说受油机是静止的，所选的参照物是？', '["地面","加油机","天空中的云","远处的高山"]', '{"correct_index":1}', '【八上·物理·第一章 机械运动】受油机与加油机保持相同速度、相对位置不变，以加油机为参照物它静止；以地面为参照物两机都在高速飞行。', 'normal', '第一章 机械运动', '参照物的选择', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_35', 'physics', 8, 'choice', '「男低音高声歌唱，女高音轻声伴唱」中，「低」和「高声」分别描述声音的？', '["音调与响度","响度与音调","音色与音调","音调与音色"]', '{"correct_index":0}', '【八上·物理·第二章 声现象】「低/高音」指音调，由频率决定；「高声/轻声」指响度，与振幅有关。三者中音色用于分辨是谁或什么乐器。', 'hard', '第二章 声现象', '音调、响度、音色辨析', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_36', 'physics', 8, 'choice', '摩托车安装消声器，属于在哪一环节减弱噪声？', '["在人耳处","在传播过程中","在声源处","在接收端"]', '{"correct_index":2}', '【八上·物理·第二章 声现象】消声器直接减少声源发出的噪声；隔音墙是在传播过程中减弱，戴耳塞是在人耳处减弱。', 'easy', '第二章 声现象', '控制噪声的三条途径', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_37', 'physics', 8, 'choice', '看到闪电后约 3 s 听到雷声（声速按 340 m/s 计），打雷处离人约？', '["340 m","1020 m","680 m","120 m"]', '{"correct_index":1}', '【八上·物理·第二章 声现象】光速极大可忽略传播时间，距离 s = vt = 340 m/s × 3 s = 1020 m。', 'normal', '第二章 声现象', '声速的简单计算', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_38', 'physics', 8, 'choice', '晶体熔化图像中出现一段温度不变的水平线，这段说明？', '["晶体停止吸热","熔化已经结束","物质正在快速升温","晶体继续吸热、正在熔化，温度保持在熔点"]', '{"correct_index":3}', '【八上·物理·第三章 物态变化】晶体熔化时吸热但温度不变，处于固液共存态；非晶体没有固定熔点，图像中不会出现水平段。', 'normal', '第三章 物态变化', '晶体熔化图像', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_39', 'physics', 8, 'choice', '下列现象中属于凝华的是？', '["冬天早晨草木上出现霜","湿衣服晾干","冰棍周围冒「白气」","冰雪消融"]', '{"correct_index":0}', '【八上·物理·第三章 物态变化】霜是空气中的水蒸气直接变成小冰晶，属凝华放热；晾干是汽化，「白气」是液化，冰雪消融是熔化。', 'normal', '第三章 物态变化', '凝华现象辨析', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_40', 'physics', 8, 'choice', '把湿衣服摊开晾在通风向阳处，下列方法中没有用到的是？', '["提高液体温度","增大液体表面积","降低液体温度","加快液体表面空气流动"]', '{"correct_index":2}', '【八上·物理·第三章 物态变化】向阳提高温度、摊开增大表面积、通风加快表面空气流动，三者都能加快蒸发；「降低温度」只会减慢蒸发。', 'normal', '第三章 物态变化', '影响蒸发快慢的因素', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_41', 'physics', 8, 'choice', '人站在平面镜前 2 m 处，若向镜面靠近 0.5 m，此时人与像的距离及像的大小变化是？', '["4 m，变小","3 m，不变","3 m，变大","4 m，不变"]', '{"correct_index":1}', '【八上·物理·第四章 光现象】此时人距镜 1.5 m，像距镜也为 1.5 m，人与像相距 3 m；平面镜成的像始终与物等大，与距离无关。', 'hard', '第四章 光现象', '平面镜成像的动态分析', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_42', 'physics', 8, 'choice', '入射光线与镜面成 30° 角，则反射角是？', '["30°","45°","90°","60°"]', '{"correct_index":3}', '【八上·物理·第四章 光现象】入射角是入射光线与法线的夹角 = 90° − 30° = 60°，反射角等于入射角，也是 60°。', 'normal', '第四章 光现象', '反射角的计算', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_43', 'physics', 8, 'choice', '光从水斜射入空气时，折射角与入射角的关系是？', '["折射角大于入射角","折射角小于入射角","两者一定相等","折射角恒为 90°"]', '{"correct_index":0}', '【八上·物理·第四章 光现象】光从水（较密介质）斜射入空气时折射光线远离法线，折射角大于入射角；垂直入射时传播方向不变。', 'normal', '第四章 光现象', '光的折射规律', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_44', 'physics', 8, 'choice', '阳光下看见一朵红花呈红色，是因为它？', '["吸收红光","透过红光","反射红光而吸收其他色光","自身发出红光"]', '{"correct_index":2}', '【八上·物理·第四章 光现象】不透明物体的颜色由它反射的色光决定，红花反射红光、吸收其他色光；白色物体反射所有色光，黑色物体几乎全部吸收。', 'normal', '第四章 光现象', '不透明物体的颜色', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_45', 'physics', 8, 'choice', '物体沿主轴从 2f 以外向凸透镜靠近（仍大于 f）时，像与像距如何变化？', '["像变小，像距变小","像变大，像距变大","像大小不变，像距变小","像变大，像距变小"]', '{"correct_index":1}', '【八上·物理·第五章 透镜及其应用】成实像时「物近像远像变大」：物距减小，像距增大、像也变大；到 u = 2f 时成等大实像，越过 2f 后成放大实像。', 'hard', '第五章 透镜及其应用', '凸透镜成像的动态规律', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_46', 'physics', 8, 'choice', '投影仪（幻灯机）在屏幕上成的是？', '["正立、放大的虚像","倒立、缩小的实像","正立、等大的虚像","倒立、放大的实像"]', '{"correct_index":3}', '【八上·物理·第五章 透镜及其应用】f < u < 2f 时凸透镜成倒立、放大的实像，应用是投影仪；所以幻灯片要倒着放，屏幕上才是正的。', 'normal', '第五章 透镜及其应用', '凸透镜成像的应用', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_47', 'physics', 8, 'choice', '远视眼看近处不清楚，应佩戴哪种透镜矫正？', '["凸透镜","凹透镜","平面镜","三棱镜"]', '{"correct_index":0}', '【八上·物理·第五章 透镜及其应用】远视眼成像落在视网膜后方，需用会聚作用的凸透镜；近视眼成像落在视网膜前方，用发散作用的凹透镜。', 'normal', '第五章 透镜及其应用', '近视与远视的矫正', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_48', 'physics', 8, 'choice', '某物体质量 54 g、体积 20 cm³，它的密度是？', '["0.37 g/cm³","270 g/cm³","2.7 g/cm³","2.7 × 10³ g/cm³"]', '{"correct_index":2}', '【八上·物理·第六章 质量与密度】ρ = m/V = 54 g ÷ 20 cm³ = 2.7 g/cm³，换算为 2.7 × 10³ kg/m³（注意不是 g/cm³）。', 'normal', '第六章 质量与密度', '密度的计算与单位', 3, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_49', 'physics', 8, 'choice', '一瓶矿泉水喝掉一半后，剩下水的密度？', '["变为原来的一半","变为原来的两倍","与剩余体积成正比","保持不变"]', '{"correct_index":3}', '【八上·物理·第六章 质量与密度】密度是物质本身的特性，与质量、体积多少无关；水减半时质量与体积同比减小，比值不变。', 'easy', '第六章 质量与密度', '密度是物质的特性', 2, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
VALUES ('q_g8a_physics_50', 'physics', 8, 'choice', '测盐水密度：先测烧杯和盐水总质量 m₁，倒一部分入量筒读出体积 V，再测剩余盐水和烧杯质量 m₂。盐水密度表达式是？', '["m₁ / V","(m₁ − m₂) / V","m₂ / V","(m₁ + m₂) / V"]', '{"correct_index":1}', '【八上·物理·第六章 质量与密度】量筒中盐水的质量是两次称量之差 m₁ − m₂，故 ρ = (m₁ − m₂)/V。这样倒不干净也不会造成误差，是教材推荐方案。', 'hard', '第六章 质量与密度', '测量液体密度的实验', 4, 'active', 'builtin', strftime('%Y-%m-%dT%H:%M:%SZ','now'));
-- 章节补写：题组按「科目 + 章节」自动组建，老库行缺章节时在此补齐。
UPDATE questions SET chapter = '第一单元 活动·探究', topic = '消息二则' WHERE id = 'q_g8a_chinese_01' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一单元 活动·探究', topic = '新闻体裁辨析' WHERE id = 'q_g8a_chinese_02' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二单元 传记与回忆性散文', topic = '藤野先生' WHERE id = 'q_g8a_chinese_03' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三单元 山水小品', topic = '三峡' WHERE id = 'q_g8a_chinese_04' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三单元 唐诗五首', topic = '使至塞上' WHERE id = 'q_g8a_chinese_05' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第四单元 散文', topic = '背影' WHERE id = 'q_g8a_chinese_06' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第五单元 说明文', topic = '说明方法' WHERE id = 'q_g8a_chinese_07' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六单元 诗词五首', topic = '春望' WHERE id = 'q_g8a_chinese_08' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六单元 古文', topic = '周亚夫军细柳' WHERE id = 'q_g8a_chinese_09' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六单元 《孟子》三章', topic = '富贵不能淫' WHERE id = 'q_g8a_chinese_10' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十三章 三角形', topic = '三角形的内角' WHERE id = 'q_g8a_math_01' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十三章 三角形', topic = '三角形的边' WHERE id = 'q_g8a_math_02' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十三章 三角形', topic = '三角形的外角' WHERE id = 'q_g8a_math_03' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十四章 全等三角形', topic = '全等的判定' WHERE id = 'q_g8a_math_04' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十五章 轴对称', topic = '等腰三角形' WHERE id = 'q_g8a_math_05' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十五章 轴对称', topic = '等边三角形' WHERE id = 'q_g8a_math_06' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十六章 整式的乘法', topic = '同底数幂的乘法' WHERE id = 'q_g8a_math_07' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十六章 整式的乘法', topic = '平方差公式' WHERE id = 'q_g8a_math_08' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十七章 因式分解', topic = '公式法' WHERE id = 'q_g8a_math_09' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十八章 分式', topic = '分式有意义的条件' WHERE id = 'q_g8a_math_10' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 1 Happy Holiday', topic = '一般过去时特殊疑问句' WHERE id = 'q_g8a_english_01' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 1 Happy Holiday', topic = '不规则动词过去式' WHERE id = 'q_g8a_english_02' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 3 Same or Different?', topic = '形容词比较级' WHERE id = 'q_g8a_english_03' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 4 Amazing Plants and Animals', topic = '形容词最高级' WHERE id = 'q_g8a_english_04' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 3 Same or Different?', topic = 'as...as 同级比较' WHERE id = 'q_g8a_english_05' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 5 What a Delicious Meal!', topic = 'What 引导的感叹句' WHERE id = 'q_g8a_english_06' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 6 Plan for Yourself', topic = 'be going to 表计划' WHERE id = 'q_g8a_english_07' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 7 When Tomorrow Comes', topic = 'will 表将来' WHERE id = 'q_g8a_english_08' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 2 Home Sweet Home', topic = '家务劳动短语' WHERE id = 'q_g8a_english_09' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 8 Let''s Communicate!', topic = 'if 条件状语从句' WHERE id = 'q_g8a_english_10' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二章 声现象', topic = '声音的传播条件' WHERE id = 'q_g8a_physics_01' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一章 机械运动', topic = '运动的快慢' WHERE id = 'q_g8a_physics_02' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六章 质量与密度', topic = '质量是物体的属性' WHERE id = 'q_g8a_physics_03' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二章 声现象', topic = '声音的特性' WHERE id = 'q_g8a_physics_04' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三章 物态变化', topic = '物态变化的吸放热' WHERE id = 'q_g8a_physics_05' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第四章 光现象', topic = '平面镜成像' WHERE id = 'q_g8a_physics_06' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第四章 光现象', topic = '光的折射规律' WHERE id = 'q_g8a_physics_07' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第五章 透镜及其应用', topic = '凸透镜成像规律' WHERE id = 'q_g8a_physics_08' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六章 质量与密度', topic = '密度' WHERE id = 'q_g8a_physics_09' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二章 跨学科实践', topic = '噪声的控制' WHERE id = 'q_g8a_physics_10' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一单元 走进社会生活', topic = '我们都是社会的一员' WHERE id = 'q_g8a_ethics_01' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一单元 走进社会生活', topic = '社会关系的类型' WHERE id = 'q_g8a_ethics_02' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一单元 走进社会生活', topic = '养成亲社会行为' WHERE id = 'q_g8a_ethics_03' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一单元 走进社会生活', topic = '营造清朗空间' WHERE id = 'q_g8a_ethics_04' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二单元 维护社会秩序', topic = '维护秩序靠规则' WHERE id = 'q_g8a_ethics_05' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二单元 维护社会秩序', topic = '自由与规则' WHERE id = 'q_g8a_ethics_06' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二单元 维护社会秩序', topic = '文明有礼' WHERE id = 'q_g8a_ethics_07' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二单元 维护社会秩序', topic = '学会依法办事' WHERE id = 'q_g8a_ethics_08' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第四单元 维护国家利益', topic = '总体国家安全观' WHERE id = 'q_g8a_ethics_09' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第四单元 维护国家利益', topic = '国家利益至上' WHERE id = 'q_g8a_ethics_10' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一单元 中国开始沦为半殖民地半封建社会', topic = '鸦片战争' WHERE id = 'q_g8a_history_01' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一单元 中国开始沦为半殖民地半封建社会', topic = '《南京条约》' WHERE id = 'q_g8a_history_02' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二单元 早期现代化的初步探索和民族危机加剧', topic = '洋务运动' WHERE id = 'q_g8a_history_03' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二单元 早期现代化的初步探索和民族危机加剧', topic = '戊戌变法' WHERE id = 'q_g8a_history_04' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三单元 资产阶级民主革命与中华民国的建立', topic = '辛亥革命' WHERE id = 'q_g8a_history_05' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第四单元 新民主主义革命的兴起', topic = '五四运动' WHERE id = 'q_g8a_history_06' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第四单元 新民主主义革命的兴起', topic = '中国共产党诞生' WHERE id = 'q_g8a_history_07' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第五单元 从国共合作到农村革命根据地的建立', topic = '遵义会议' WHERE id = 'q_g8a_history_08' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六单元 中华民族的抗日战争', topic = '七七事变' WHERE id = 'q_g8a_history_09' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第七单元 人民解放战争', topic = '三大战役' WHERE id = 'q_g8a_history_10' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一章 从世界看中国', topic = '疆域' WHERE id = 'q_g8a_geography_01' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一章 从世界看中国', topic = '行政区划' WHERE id = 'q_g8a_geography_02' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一章 从世界看中国', topic = '人口分布' WHERE id = 'q_g8a_geography_03' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一章 从世界看中国', topic = '民族分布' WHERE id = 'q_g8a_geography_04' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二章 中国的自然环境', topic = '地形和地势' WHERE id = 'q_g8a_geography_05' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二章 中国的自然环境', topic = '三级阶梯界线' WHERE id = 'q_g8a_geography_06' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二章 中国的自然环境', topic = '秦岭—淮河线' WHERE id = 'q_g8a_geography_07' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二章 中国的自然环境', topic = '黄河的治理' WHERE id = 'q_g8a_geography_08' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三章 中国的自然资源', topic = '水资源' WHERE id = 'q_g8a_geography_09' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第五章 建设美丽中国', topic = '环境保护与发展' WHERE id = 'q_g8a_geography_10' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六章 人体生命活动的调节', topic = '眼与视觉' WHERE id = 'q_g8a_biology_01' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六章 人体生命活动的调节', topic = '视觉的形成' WHERE id = 'q_g8a_biology_02' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六章 人体生命活动的调节', topic = '近视及其矫正' WHERE id = 'q_g8a_biology_03' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六章 人体生命活动的调节', topic = '神经系统的组成' WHERE id = 'q_g8a_biology_04' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六章 人体生命活动的调节', topic = '反射与反射弧' WHERE id = 'q_g8a_biology_05' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六章 人体生命活动的调节', topic = '简单反射与复杂反射' WHERE id = 'q_g8a_biology_06' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六章 人体生命活动的调节', topic = '激素调节' WHERE id = 'q_g8a_biology_07' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第七章 健康地生活', topic = '传染病流行的环节' WHERE id = 'q_g8a_biology_08' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第七章 健康地生活', topic = '免疫与免疫规划' WHERE id = 'q_g8a_biology_09' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第五单元 生态系统', topic = '食物链' WHERE id = 'q_g8a_biology_10' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一单元 活动·探究', topic = '消息的结构' WHERE id = 'q_g8a_chinese_11' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一单元 活动·探究', topic = '新闻的真实性与时效性' WHERE id = 'q_g8a_chinese_12' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一单元 活动·探究', topic = '新闻体裁辨析' WHERE id = 'q_g8a_chinese_13' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二单元 传记与回忆性散文', topic = '回忆鲁迅先生' WHERE id = 'q_g8a_chinese_14' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二单元 传记与回忆性散文', topic = '美丽的颜色' WHERE id = 'q_g8a_chinese_15' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二单元 传记与回忆性散文', topic = '《红星照耀中国》' WHERE id = 'q_g8a_chinese_16' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三单元 山水小品', topic = '答谢中书书' WHERE id = 'q_g8a_chinese_17' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三单元 山水小品', topic = '记承天寺夜游' WHERE id = 'q_g8a_chinese_18' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三单元 唐诗五首', topic = '黄鹤楼' WHERE id = 'q_g8a_chinese_19' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三单元 唐诗五首', topic = '钱塘湖春行' WHERE id = 'q_g8a_chinese_20' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第四单元 散文', topic = '白杨礼赞' WHERE id = 'q_g8a_chinese_21' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第四单元 散文', topic = '昆明的雨' WHERE id = 'q_g8a_chinese_22' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第四单元 散文', topic = '《红岩》整本书阅读' WHERE id = 'q_g8a_chinese_23' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第五单元 说明文', topic = '苏州园林' WHERE id = 'q_g8a_chinese_24' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第五单元 说明文', topic = '说明方法：列数字' WHERE id = 'q_g8a_chinese_25' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第五单元 说明文', topic = '说明顺序' WHERE id = 'q_g8a_chinese_26' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六单元 古文', topic = '愚公移山' WHERE id = 'q_g8a_chinese_27' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六单元 诗词五首', topic = '饮酒（其五）' WHERE id = 'q_g8a_chinese_28' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六单元 诗词五首', topic = '雁门太守行' WHERE id = 'q_g8a_chinese_29' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六单元 《孟子》三章', topic = '得道多助，失道寡助' WHERE id = 'q_g8a_chinese_30' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十三章 三角形', topic = '直角三角形的两锐角' WHERE id = 'q_g8a_math_11' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十三章 三角形', topic = '三角形的中线' WHERE id = 'q_g8a_math_12' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十三章 三角形', topic = '三角形的稳定性' WHERE id = 'q_g8a_math_13' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十三章 三角形', topic = '三角形的高' WHERE id = 'q_g8a_math_14' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十四章 全等三角形', topic = '全等的概念' WHERE id = 'q_g8a_math_15' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十四章 全等三角形', topic = '全等的判定' WHERE id = 'q_g8a_math_16' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十四章 全等三角形', topic = '角平分线的性质' WHERE id = 'q_g8a_math_17' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十五章 轴对称', topic = '垂直平分线的性质' WHERE id = 'q_g8a_math_18' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十五章 轴对称', topic = '等腰三角形三线合一' WHERE id = 'q_g8a_math_19' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十六章 整式的乘法', topic = '幂的乘方' WHERE id = 'q_g8a_math_20' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十六章 整式的乘法', topic = '积的乘方' WHERE id = 'q_g8a_math_21' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十六章 整式的乘法', topic = '同底数幂的除法' WHERE id = 'q_g8a_math_22' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十六章 整式的乘法', topic = '单项式乘单项式' WHERE id = 'q_g8a_math_23' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十六章 整式的乘法', topic = '完全平方公式' WHERE id = 'q_g8a_math_24' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十七章 因式分解', topic = '提公因式法' WHERE id = 'q_g8a_math_25' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十七章 因式分解', topic = '公式法：完全平方' WHERE id = 'q_g8a_math_26' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十八章 分式', topic = '分式的基本性质' WHERE id = 'q_g8a_math_27' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十八章 分式', topic = '分式值为零的条件' WHERE id = 'q_g8a_math_28' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十八章 分式', topic = '负整数指数幂' WHERE id = 'q_g8a_math_29' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十八章 分式', topic = '分式方程的验根' WHERE id = 'q_g8a_math_30' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 1 Happy Holiday', topic = '不定代词 anything' WHERE id = 'q_g8a_english_11' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 1 Happy Holiday', topic = '不定代词 nothing' WHERE id = 'q_g8a_english_12' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 1 Happy Holiday', topic = '特殊疑问词 How' WHERE id = 'q_g8a_english_13' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 2 Home Sweet Home', topic = 'Could you please 表请求' WHERE id = 'q_g8a_english_14' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 2 Home Sweet Home', topic = '请求与应答' WHERE id = 'q_g8a_english_15' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 2 Home Sweet Home', topic = '家务劳动词汇' WHERE id = 'q_g8a_english_16' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 3 Same or Different?', topic = 'both 的用法' WHERE id = 'q_g8a_english_17' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 3 Same or Different?', topic = '多音节形容词比较级' WHERE id = 'q_g8a_english_18' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 3 Same or Different?', topic = '比较级与最高级辨析' WHERE id = 'q_g8a_english_19' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 4 Amazing Plants and Animals', topic = '形容词最高级' WHERE id = 'q_g8a_english_20' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 4 Amazing Plants and Animals', topic = 'one of the + 最高级' WHERE id = 'q_g8a_english_21' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 5 What a Delicious Meal!', topic = 'how much / how many' WHERE id = 'q_g8a_english_22' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 5 What a Delicious Meal!', topic = 'How 引导的感叹句' WHERE id = 'q_g8a_english_23' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 5 What a Delicious Meal!', topic = '顺序副词' WHERE id = 'q_g8a_english_24' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 6 Plan for Yourself', topic = 'be going to 与职业表达' WHERE id = 'q_g8a_english_25' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 6 Plan for Yourself', topic = 'be going to 的 be 动词' WHERE id = 'q_g8a_english_26' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 7 When Tomorrow Comes', topic = 'there will be' WHERE id = 'q_g8a_english_27' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 7 When Tomorrow Comes', topic = 'more / less / fewer' WHERE id = 'q_g8a_english_28' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 8 Let''s Communicate!', topic = 'should 提建议' WHERE id = 'q_g8a_english_29' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 8 Let''s Communicate!', topic = '交际用语：回应道歉' WHERE id = 'q_g8a_english_30' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一章 机械运动', topic = '长度和时间的测量' WHERE id = 'q_g8a_physics_11' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一章 机械运动', topic = '速度单位换算' WHERE id = 'q_g8a_physics_12' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一章 机械运动', topic = '参照物与运动的相对性' WHERE id = 'q_g8a_physics_13' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一章 机械运动', topic = '误差与错误' WHERE id = 'q_g8a_physics_14' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二章 声现象', topic = '声音的产生' WHERE id = 'q_g8a_physics_15' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二章 声现象', topic = '声速' WHERE id = 'q_g8a_physics_16' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二章 声现象', topic = '声音的特性：音色' WHERE id = 'q_g8a_physics_17' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二章 声现象', topic = '声音的特性：音调' WHERE id = 'q_g8a_physics_18' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二章 声现象', topic = '声的利用' WHERE id = 'q_g8a_physics_19' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三章 物态变化', topic = '温度计的使用' WHERE id = 'q_g8a_physics_20' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三章 物态变化', topic = '熔化与凝固' WHERE id = 'q_g8a_physics_21' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三章 物态变化', topic = '液化' WHERE id = 'q_g8a_physics_22' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三章 物态变化', topic = '升华与凝华' WHERE id = 'q_g8a_physics_23' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三章 物态变化', topic = '蒸发与沸腾' WHERE id = 'q_g8a_physics_24' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第四章 光现象', topic = '光的直线传播' WHERE id = 'q_g8a_physics_25' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第四章 光现象', topic = '光的反射定律' WHERE id = 'q_g8a_physics_26' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第四章 光现象', topic = '镜面反射与漫反射' WHERE id = 'q_g8a_physics_27' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第四章 光现象', topic = '光的色散' WHERE id = 'q_g8a_physics_28' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第五章 透镜及其应用', topic = '凸透镜成像：放大镜' WHERE id = 'q_g8a_physics_29' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六章 质量与密度', topic = '密度的定义' WHERE id = 'q_g8a_physics_30' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三单元 唐诗五首', topic = '名句默写：野望' WHERE id = 'q_g8a_chinese_31' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三单元 唐诗五首', topic = '名句默写：渡荆门送别' WHERE id = 'q_g8a_chinese_32' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三单元 唐诗五首', topic = '诗歌赏析：使至塞上' WHERE id = 'q_g8a_chinese_33' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三单元 山水小品', topic = '文言实词：通假字' WHERE id = 'q_g8a_chinese_34' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三单元 山水小品', topic = '文言实词：词类活用' WHERE id = 'q_g8a_chinese_35' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三单元 山水小品', topic = '文言虚词：但' WHERE id = 'q_g8a_chinese_36' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三单元 山水小品', topic = '文言实词：曦' WHERE id = 'q_g8a_chinese_37' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六单元 古文', topic = '文言实词：词类活用' WHERE id = 'q_g8a_chinese_38' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六单元 古文', topic = '文言实词：通假字' WHERE id = 'q_g8a_chinese_39' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六单元 《孟子》三章', topic = '名句默写：生于忧患，死于安乐' WHERE id = 'q_g8a_chinese_40' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '综合性学习 语言运用', topic = '病句辨析' WHERE id = 'q_g8a_chinese_41' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '综合性学习 语言运用', topic = '成语运用辨析' WHERE id = 'q_g8a_chinese_42' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一单元 活动·探究', topic = '拟写新闻标题' WHERE id = 'q_g8a_chinese_43' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第五单元 说明文', topic = '说明文语言的准确性' WHERE id = 'q_g8a_chinese_44' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第五单元 说明文', topic = '说明顺序：逻辑顺序' WHERE id = 'q_g8a_chinese_45' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二单元 传记与回忆性散文', topic = '纪实作品阅读' WHERE id = 'q_g8a_chinese_46' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第四单元 散文', topic = '《红岩》人物形象' WHERE id = 'q_g8a_chinese_47' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六单元 诗词五首', topic = '诗歌情感：春望' WHERE id = 'q_g8a_chinese_48' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三单元 唐诗五首', topic = '律诗常识' WHERE id = 'q_g8a_chinese_49' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六单元 《孟子》三章', topic = '论证思路' WHERE id = 'q_g8a_chinese_50' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十三章 三角形', topic = '三边关系与分类讨论' WHERE id = 'q_g8a_math_31' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十三章 三角形', topic = '内角和与方程思想' WHERE id = 'q_g8a_math_32' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十三章 三角形', topic = '外角与三角形形状' WHERE id = 'q_g8a_math_33' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十四章 全等三角形', topic = 'SAS 判定的条件补充' WHERE id = 'q_g8a_math_34' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十四章 全等三角形', topic = '角平分线性质应用' WHERE id = 'q_g8a_math_35' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十五章 轴对称', topic = '垂直平分线性质应用' WHERE id = 'q_g8a_math_36' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十五章 轴对称', topic = '等腰三角形边长的分类讨论' WHERE id = 'q_g8a_math_37' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十五章 轴对称', topic = '等腰三角形角的分类讨论' WHERE id = 'q_g8a_math_38' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十六章 整式的乘法', topic = '完全平方公式变形求值' WHERE id = 'q_g8a_math_39' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十六章 整式的乘法', topic = '平方差公式的灵活运用' WHERE id = 'q_g8a_math_40' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十六章 整式的乘法', topic = '同底数幂乘法的逆用' WHERE id = 'q_g8a_math_41' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十七章 因式分解', topic = '提公因式与公式法综合' WHERE id = 'q_g8a_math_42' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十七章 因式分解', topic = '二次三项式的分解' WHERE id = 'q_g8a_math_43' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十八章 分式', topic = '分式的约分化简' WHERE id = 'q_g8a_math_44' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十八章 分式', topic = '分式方程的解法' WHERE id = 'q_g8a_math_45' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十八章 分式', topic = '由增根求参数' WHERE id = 'q_g8a_math_46' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十八章 分式', topic = '零指数幂与负整数指数幂' WHERE id = 'q_g8a_math_47' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十八章 分式', topic = '分式值为零的易错点' WHERE id = 'q_g8a_math_48' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十五章 轴对称', topic = '最短路径问题' WHERE id = 'q_g8a_math_49' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第十三章 三角形', topic = '多边形内角和' WHERE id = 'q_g8a_math_50' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 1 Happy Holiday', topic = '一般过去时 be 动词' WHERE id = 'q_g8a_english_31' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 1 Happy Holiday', topic = '复合不定代词作主语' WHERE id = 'q_g8a_english_32' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 1 Happy Holiday', topic = '不定代词的修饰语后置' WHERE id = 'q_g8a_english_33' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 2 Home Sweet Home', topic = '家务短语 make the bed' WHERE id = 'q_g8a_english_34' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 2 Home Sweet Home', topic = '延续性动词 keep' WHERE id = 'q_g8a_english_35' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 3 Same or Different?', topic = '比较级的修饰语 much' WHERE id = 'q_g8a_english_36' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 3 Same or Different?', topic = 'the + 比较级, the + 比较级' WHERE id = 'q_g8a_english_37' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 3 Same or Different?', topic = 'any other + 单数表最高级' WHERE id = 'q_g8a_english_38' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 4 Amazing Plants and Animals', topic = '三者比较用最高级' WHERE id = 'q_g8a_english_39' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 4 Amazing Plants and Animals', topic = '最高级与比较范围' WHERE id = 'q_g8a_english_40' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 5 What a Delicious Meal!', topic = 'What 感叹句与不可数名词' WHERE id = 'q_g8a_english_41' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 5 What a Delicious Meal!', topic = '不可数名词的量化' WHERE id = 'q_g8a_english_42' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 5 What a Delicious Meal!', topic = '祈使句的否定式' WHERE id = 'q_g8a_english_43' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 6 Plan for Yourself', topic = 'be going to 与 will 辨析' WHERE id = 'q_g8a_english_44' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 6 Plan for Yourself', topic = 'there be 的将来式' WHERE id = 'q_g8a_english_45' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 7 When Tomorrow Comes', topic = 'less 修饰不可数名词' WHERE id = 'q_g8a_english_46' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 7 When Tomorrow Comes', topic = 'more / less / fewer 辨析' WHERE id = 'q_g8a_english_47' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 8 Let''s Communicate!', topic = 'if 从句主将从现' WHERE id = 'q_g8a_english_48' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 8 Let''s Communicate!', topic = '请求的礼貌应答' WHERE id = 'q_g8a_english_49' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = 'Unit 8 Let''s Communicate!', topic = '提建议句型 Why not + 原形' WHERE id = 'q_g8a_english_50' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一章 机械运动', topic = '速度计算与单位换算' WHERE id = 'q_g8a_physics_31' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一章 机械运动', topic = 's-t 图像' WHERE id = 'q_g8a_physics_32' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一章 机械运动', topic = '平均速度的计算' WHERE id = 'q_g8a_physics_33' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第一章 机械运动', topic = '参照物的选择' WHERE id = 'q_g8a_physics_34' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二章 声现象', topic = '音调、响度、音色辨析' WHERE id = 'q_g8a_physics_35' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二章 声现象', topic = '控制噪声的三条途径' WHERE id = 'q_g8a_physics_36' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第二章 声现象', topic = '声速的简单计算' WHERE id = 'q_g8a_physics_37' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三章 物态变化', topic = '晶体熔化图像' WHERE id = 'q_g8a_physics_38' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三章 物态变化', topic = '凝华现象辨析' WHERE id = 'q_g8a_physics_39' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第三章 物态变化', topic = '影响蒸发快慢的因素' WHERE id = 'q_g8a_physics_40' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第四章 光现象', topic = '平面镜成像的动态分析' WHERE id = 'q_g8a_physics_41' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第四章 光现象', topic = '反射角的计算' WHERE id = 'q_g8a_physics_42' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第四章 光现象', topic = '光的折射规律' WHERE id = 'q_g8a_physics_43' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第四章 光现象', topic = '不透明物体的颜色' WHERE id = 'q_g8a_physics_44' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第五章 透镜及其应用', topic = '凸透镜成像的动态规律' WHERE id = 'q_g8a_physics_45' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第五章 透镜及其应用', topic = '凸透镜成像的应用' WHERE id = 'q_g8a_physics_46' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第五章 透镜及其应用', topic = '近视与远视的矫正' WHERE id = 'q_g8a_physics_47' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六章 质量与密度', topic = '密度的计算与单位' WHERE id = 'q_g8a_physics_48' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六章 质量与密度', topic = '密度是物质的特性' WHERE id = 'q_g8a_physics_49' AND source = 'builtin' AND chapter = '';
UPDATE questions SET chapter = '第六章 质量与密度', topic = '测量液体密度的实验' WHERE id = 'q_g8a_physics_50' AND source = 'builtin' AND chapter = '';
-- 星级补写：按难度给内置题标 2/3/4 星，供差异化时长奖励使用。
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_01' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_chinese_02' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_04' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_06' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_08' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_09' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_math_01' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_math_04' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_math_05' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_math_06' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_math_07' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_01' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_02' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_03' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_08' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_english_10' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_physics_01' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_physics_02' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_physics_09' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_physics_10' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_ethics_01' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_ethics_03' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_ethics_04' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_ethics_05' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_ethics_07' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_ethics_09' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_history_01' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_history_02' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_history_06' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_history_07' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_geography_01' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_geography_02' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_geography_05' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_geography_06' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_geography_07' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_geography_10' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_biology_01' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_biology_02' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_biology_03' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_biology_04' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_biology_06' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_biology_09' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_11' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_12' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_14' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_15' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_16' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_17' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_18' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_22' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_23' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_24' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_25' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_27' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_28' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_30' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_math_11' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_math_13' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_math_14' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_math_15' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_math_16' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_math_18' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_math_19' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_math_20' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_math_22' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_math_23' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_math_24' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_math_27' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_math_30' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_12' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_13' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_14' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_16' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_17' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_19' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_20' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_22' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_24' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_25' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_26' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_29' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_physics_11' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_physics_12' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_physics_14' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_physics_15' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_physics_16' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_physics_18' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_physics_20' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_physics_21' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_physics_22' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_physics_25' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_physics_26' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_physics_27' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_physics_28' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_physics_29' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_physics_30' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_chinese_34' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_chinese_38' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_chinese_39' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_40' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_chinese_41' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_chinese_42' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_chinese_44' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_chinese_46' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_chinese_50' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_math_31' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_math_33' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_math_35' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_math_37' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_math_38' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_math_40' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_math_41' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_math_45' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_math_46' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_math_48' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_math_49' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_32' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_34' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_english_35' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_english_37' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_english_38' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_40' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_english_41' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_english_44' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_46' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_english_49' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_physics_33' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_physics_35' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_physics_36' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_physics_41' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_physics_45' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 2 WHERE id = 'q_g8a_physics_49' AND source = 'builtin' AND stars = 3;
UPDATE questions SET stars = 4 WHERE id = 'q_g8a_physics_50' AND source = 'builtin' AND stars = 3;
-- 年级迁移：旧版「初中 = 7」→ 初二 = 8
UPDATE questions SET grade = 8 WHERE id LIKE 'q_g8a_%' AND source = 'builtin' AND grade = 7;
COMMIT;
