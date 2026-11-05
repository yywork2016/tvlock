package com.kidslock.tv.core

import android.util.Base64
import java.security.MessageDigest
import java.security.SecureRandom
import javax.crypto.SecretKeyFactory
import javax.crypto.spec.PBEKeySpec

/**
 * 家长 PIN 的离线校验：加盐 PBKDF2，不保存明文。
 *
 * 编码格式 `迭代次数:salt(base64):hash(base64)` 与服务端 `internal/api/pin.go`
 * 完全一致，因此家长端设置的 PIN（服务端生成 verifier）可以直接在这台电视上校验，
 * 反过来本地设置的 PIN 也能被服务端识别——一套口令，断网也能解锁。
 */
object PinHasher {

    /** 与服务端保持一致；校验时以 verifier 里携带的次数为准。 */
    private const val ITERATIONS = 20000
    private const val KEY_LENGTH = 256

    fun create(pin: String): String {
        val salt = ByteArray(16)
        SecureRandom().nextBytes(salt)
        val hash = derive(pin, salt, ITERATIONS)
        return "$ITERATIONS:${encode(salt)}:${encode(hash)}"
    }

    fun verify(pin: String, verifier: String?): Boolean {
        if (verifier.isNullOrEmpty()) return false
        val parts = verifier.split(":")
        if (parts.size != 3) return false
        val iterations = parts[0].toIntOrNull() ?: return false
        val salt = runCatching { decode(parts[1]) }.getOrNull() ?: return false
        val expected = runCatching { decode(parts[2]) }.getOrNull() ?: return false
        val actual = derive(pin, salt, iterations)
        return MessageDigest.isEqual(expected, actual)
    }

    private fun derive(pin: String, salt: ByteArray, iterations: Int): ByteArray {
        val spec = PBEKeySpec(pin.toCharArray(), salt, iterations, KEY_LENGTH)
        val factory = SecretKeyFactory.getInstance("PBKDF2WithHmacSHA256")
        return factory.generateSecret(spec).encoded
    }

    private fun encode(bytes: ByteArray): String =
        Base64.encodeToString(bytes, Base64.NO_WRAP)

    private fun decode(text: String): ByteArray =
        Base64.decode(text, Base64.NO_WRAP)
}
