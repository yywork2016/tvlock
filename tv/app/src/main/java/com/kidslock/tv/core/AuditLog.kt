package com.kidslock.tv.core

import android.content.Context
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale

/**
 * 本地审计日志（方案 §TV-10：所有进入与退出写入审计）。
 *
 * 电视端没有后台账号，先把关键动作按行落在本机，家长面板与后续上报都能读；
 * 只保留最近 [MAX_ENTRIES] 条，避免长期占用空间。
 */
object AuditLog {

    private const val PREFS = "kidslock_audit"
    private const val KEY = "events"
    private const val MAX_ENTRIES = 80

    private val format = SimpleDateFormat("yyyy-MM-dd HH:mm:ss", Locale.CHINA)

    fun record(event: String) {
        val context = AppGraph.contextOrNull() ?: return
        val prefs = context.getSharedPreferences(PREFS, Context.MODE_PRIVATE)
        val line = "${format.format(Date())} $event"
        val kept = prefs.getString(KEY, null)
            .orEmpty()
            .lineSequence()
            .filter { it.isNotBlank() }
            .toMutableList()
        kept.add(line)
        while (kept.size > MAX_ENTRIES) kept.removeAt(0)
        prefs.edit().putString(KEY, kept.joinToString("\n")).apply()
    }

    fun recent(limit: Int = 8): List<String> {
        val context = AppGraph.contextOrNull() ?: return emptyList()
        val prefs = context.getSharedPreferences(PREFS, Context.MODE_PRIVATE)
        return prefs.getString(KEY, null)
            .orEmpty()
            .lineSequence()
            .filter { it.isNotBlank() }
            .toList()
            .takeLast(limit)
            .reversed()
    }
}
