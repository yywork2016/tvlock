package com.kidslock.tv.ui.theme

import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color

object KidsLockColors {
    val bg = Color(0xFF0B1220)
    val bgDeep = Color(0xFF070C15)
    val surface = Color(0xFF16233B)
    val surfaceAlt = Color(0xFF1E2F4D)
    val text = Color(0xFFE7EEFA)
    val muted = Color(0xFF93A1BA)
    val accent = Color(0xFF0E9F8A)
    val accentBright = Color(0xFF12B39B)
    val amber = Color(0xFFE8A33D)
    val red = Color(0xFFD65454)
    val green = Color(0xFF1E9E6A)
    val focus = Color(0xFFE8A33D)
    val line = Color(0x33FFFFFF)
}

@Composable
fun KidsLockTheme(content: @Composable () -> Unit) {
    MaterialTheme(
        colorScheme = darkColorScheme(
            primary = KidsLockColors.accent,
            onPrimary = Color.White,
            background = KidsLockColors.bg,
            onBackground = KidsLockColors.text,
            surface = KidsLockColors.surface,
            onSurface = KidsLockColors.text
        ),
        typography = Typography(),
        content = content
    )
}
