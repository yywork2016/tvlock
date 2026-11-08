package com.kidslock.tv.core

import android.content.Context
import android.os.Environment
import java.io.File
import kotlin.math.max
import kotlin.random.Random

/**
 * 出题引擎。
 *
 * 1) 数学口算按年级动态生成，不依赖题库；
 * 2) 可选读取 Download/kidslock 目录下的 txt 自定义题库（Android 11+ 建议放应用私有目录）；
 * 3) 选项顺序每次随机；同一道题 24 小时内不重复。
 */
class QuizEngine(
    private val context: Context,
    private val config: ConfigStore
) {

    private var bank: List<QuizQuestion> = emptyList()
    private var bankSignature: String = ""

    fun refreshBank() {
        val files = bankFiles()
        val signature = files.joinToString("|") {
            "${it.absolutePath}:${it.length()}:${it.lastModified()}"
        }
        if (signature == bankSignature) return
        bankSignature = signature
        bank = parseBank(files)
    }

    fun nextQuestion(child: ChildProfile, easy: Boolean = false, avoidId: String? = null): QuizQuestion {
        refreshBank()
        val seen = config.seenQuestions()
        val outcomes = config.questionOutcomes()
        val now = System.currentTimeMillis()
        fun unseen(q: QuizQuestion): Boolean {
            val at = seen[q.id] ?: return true
            return now - at > SEEN_WINDOW_MILLIS
        }

        val unseenBank = bank.filter { unseen(it) && it.id != avoidId }
        if (unseenBank.isNotEmpty() && Random.nextInt(100) < 50) {
            return unseenBank.random()
        }

        val grade = if (easy) 1 else child.grade
        // 与服务端同一口径：没做过的题 → 做错过的题 → 其他（避开上一题）。
        // 之前 8 次生成都撞上「24 小时内做过」时直接返回见过/答对过的题，
        // 孩子就会看到刚答对的题又出现一次。
        var wrongCandidate: QuizQuestion? = null
        repeat(20) {
            val candidate = generateMath(grade)
            if (candidate.id == avoidId) return@repeat
            if (unseen(candidate)) return candidate
            if (outcomes[candidate.id] == false) wrongCandidate = candidate
        }
        val wrongBank = bank.filter { !unseen(it) && outcomes[it.id] == false && it.id != avoidId }
        if (wrongBank.isNotEmpty()) return wrongBank.random()
        wrongCandidate?.let { return it }

        // 全部答对过（题量不足）：允许轮转，但必须避开刚下发的那道。
        repeat(12) {
            val candidate = generateMath(grade)
            if (candidate.id != avoidId) return candidate
        }
        return generateMath(grade)
    }

    private fun bankFiles(): List<File> {
        val directories = mutableListOf<File>()
        context.getExternalFilesDir(null)?.let { directories += File(it, "kidslock") }
        @Suppress("DEPRECATION")
        directories += File(Environment.getExternalStorageDirectory(), "Download/kidslock")
        return directories.flatMap { dir ->
            dir.listFiles { file -> file.isFile && file.name.endsWith(".txt", ignoreCase = true) }
                ?.toList()
                ?: emptyList()
        }
    }

    private fun parseBank(files: List<File>): List<QuizQuestion> {
        val result = mutableListOf<QuizQuestion>()
        for (file in files) {
            runCatching {
                var subject = Subject.CUSTOM
                val answersBySubject = mutableMapOf<Subject, MutableList<String>>()
                val parsed = mutableListOf<Triple<Subject, String, String>>()

                file.forEachLine { rawLine ->
                    val line = rawLine.trim()
                    if (line.isEmpty() || line.startsWith("#")) return@forEachLine
                    if (line.startsWith("[") && line.endsWith("]")) {
                        subject = subjectOf(line.substring(1, line.length - 1))
                        return@forEachLine
                    }
                    val separator = line.indexOf('|')
                    if (separator <= 0) return@forEachLine
                    val stem = line.substring(0, separator).trim()
                    val answer = line.substring(separator + 1).trim()
                    if (stem.isEmpty() || answer.isEmpty()) return@forEachLine

                    parsed += Triple(subject, stem, answer)
                    answersBySubject.getOrPut(subject) { mutableListOf() }.add(answer)
                }

                for ((itemSubject, stem, answer) in parsed) {
                    val siblings = answersBySubject[itemSubject].orEmpty()
                    val (options, correctIndex) = buildOptions(answer, siblings)
                    result += QuizQuestion(
                        id = "bank:${file.name}:${itemSubject.name}:${stem.hashCode()}",
                        subject = itemSubject,
                        stem = stem,
                        options = options,
                        correctIndex = correctIndex,
                        explanation = "正确答案：$answer"
                    )
                }
            }
        }
        return result
    }

    // 科目映射统一走 Subject.fromServer，避免新增科目时两处映射不一致。
    private fun subjectOf(section: String): Subject = Subject.fromServer(section)

    private fun generateMath(grade: Int): QuizQuestion {
        val (stem, answer) = when (grade) {
            1 -> addSub(20)
            2 -> addSub(100)
            3 -> if (Random.nextBoolean()) multiplyTable() else addSub(200)
            4 -> if (Random.nextBoolean()) twoDigitByOneDigit() else addSub(600)
            5 -> if (Random.nextBoolean()) twoDigitByTwoDigit() else divideExact()
            else -> if (Random.nextBoolean()) twoDigitByTwoDigit() else divideExact()
        }
        val (options, correctIndex) = numericOptions(answer)
        return QuizQuestion(
            id = "math:g$grade:$stem",
            subject = Subject.MATH,
            stem = stem,
            options = options,
            correctIndex = correctIndex,
            explanation = "正确答案：$answer"
        )
    }

    private fun addSub(max: Int): Pair<String, Int> {
        return if (Random.nextBoolean()) {
            val a = Random.nextInt(1, max - 1)
            val b = Random.nextInt(1, max - a + 1)
            "$a + $b = ?" to (a + b)
        } else {
            val a = Random.nextInt(2, max + 1)
            val b = Random.nextInt(1, a)
            "$a - $b = ?" to (a - b)
        }
    }

    private fun multiplyTable(): Pair<String, Int> {
        val a = Random.nextInt(2, 10)
        val b = Random.nextInt(2, 10)
        return "$a × $b = ?" to (a * b)
    }

    private fun twoDigitByOneDigit(): Pair<String, Int> {
        val a = Random.nextInt(10, 100)
        val b = Random.nextInt(2, 10)
        return "$a × $b = ?" to (a * b)
    }

    private fun twoDigitByTwoDigit(): Pair<String, Int> {
        val a = Random.nextInt(10, 100)
        val b = Random.nextInt(10, 100)
        return "$a × $b = ?" to (a * b)
    }

    private fun divideExact(): Pair<String, Int> {
        val divisor = Random.nextInt(2, 10)
        val quotient = Random.nextInt(2, 13)
        val dividend = divisor * quotient
        return "$dividend ÷ $divisor = ?" to quotient
    }

    private fun numericOptions(answer: Int): Pair<List<String>, Int> {
        val candidates = linkedSetOf<Int>()
        listOf(1, -1, 2, -2, 3, -3, 5, -5, 10, -10, 11, 9).forEach { delta ->
            val value = answer + delta
            if (value >= 0 && value != answer) candidates += value
        }
        if (answer >= 2) candidates += answer / 2
        candidates += answer * 2

        val picks = candidates.shuffled(Random).take(3).toMutableList()
        val correct = answer
        val all = (picks + correct).shuffled(Random)
        return all.map { it.toString() } to all.indexOf(correct)
    }

    private fun buildOptions(answer: String, siblings: List<String>): Pair<List<String>, Int> {
        answer.toIntOrNull()?.let { numericAnswer ->
            return numericOptions(numericAnswer)
        }

        val picks = siblings
            .filter { it != answer }
            .distinct()
            .shuffled(Random)
            .take(3)
            .toMutableList()

        val fallbacks = listOf("以上都不对", "不确定", "都不是")
            .filter { it != answer && it !in picks }
            .toMutableList()
        while (picks.size < 3 && fallbacks.isNotEmpty()) {
            picks += fallbacks.removeFirst()
        }

        val all = (picks + answer).shuffled(Random)
        return all to max(0, all.indexOf(answer))
    }

    private companion object {
        const val SEEN_WINDOW_MILLIS = 24 * 60 * 60 * 1000L
    }
}
