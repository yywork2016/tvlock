package com.kidslock.tv.net

import android.graphics.Bitmap
import com.google.zxing.BarcodeFormat
import com.google.zxing.EncodeHintType
import com.google.zxing.qrcode.QRCodeWriter
import com.google.zxing.qrcode.decoder.ErrorCorrectionLevel

/**
 * 把服务端下发的 qr_payload 画成二维码位图。
 * 只依赖 zxing core 的编码矩阵，不引入 camera / 扫描 UI，APK 体积增量很小。
 */
fun buildPairingQrBitmap(content: String, size: Int = 420): Bitmap? {
    if (content.isEmpty()) return null
    return runCatching {
        val hints = mapOf(
            EncodeHintType.CHARACTER_SET to "UTF-8",
            EncodeHintType.ERROR_CORRECTION to ErrorCorrectionLevel.M,
            EncodeHintType.MARGIN to 1
        )
        val matrix = QRCodeWriter().encode(content, BarcodeFormat.QR_CODE, size, size, hints)
        val bitmap = Bitmap.createBitmap(size, size, Bitmap.Config.ARGB_8888)
        val pixels = IntArray(size * size)
        for (y in 0 until size) {
            val row = y * size
            for (x in 0 until size) {
                pixels[row + x] = if (matrix[x, y]) 0xFF0C1018.toInt() else 0xFFFFFFFF.toInt()
            }
        }
        bitmap.setPixels(pixels, 0, size, 0, 0, size, size)
        bitmap
    }.getOrNull()
}
