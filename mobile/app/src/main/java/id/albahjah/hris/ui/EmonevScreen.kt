package id.albahjah.hris.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material.icons.filled.Star
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import id.albahjah.hris.data.EmonevCurrent
import id.albahjah.hris.data.EmonevDraft
import id.albahjah.hris.data.EmonevMyResult
import id.albahjah.hris.data.EmonevRating
import id.albahjah.hris.data.EmonevRatee
import id.albahjah.hris.data.EmonevSubmit
import id.albahjah.hris.data.Repository
import id.albahjah.hris.data.toApiError
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.launch
import java.time.LocalDate
import java.util.Locale

/** Batas komentar per rekan, sama dengan server (D80). */
const val EMONEV_COMMENT_MAX = 500

private val Amber = Color(0xFFF59E0B)

/** Arti nilai 1-5 yang ditampilkan di bawah bintang. */
fun emonevScoreLabel(score: Int): String = when (score) {
    1 -> "Sangat kurang"
    2 -> "Kurang"
    3 -> "Cukup"
    4 -> "Baik"
    5 -> "Sangat baik"
    else -> "Belum dinilai"
}

/** Rekan yang semua aspeknya sudah dinilai. */
fun emonevRateeDone(current: EmonevCurrent, draft: EmonevDraft, ratee: String): Boolean {
    val scores = draft.scores[ratee].orEmpty()
    return current.period.criteria.all { (scores[it.id] ?: 0) in 1..5 }
}

/** Jumlah rekan yang sudah lengkap dinilai. */
fun emonevDoneCount(current: EmonevCurrent, draft: EmonevDraft): Int = current.ratees.count { emonevRateeDone(current, draft, it.employeeId) }

/** Body kirim e-monev dari draf; hanya dipanggil bila semua rekan lengkap. */
fun emonevSubmitBody(current: EmonevCurrent, draft: EmonevDraft): EmonevSubmit = EmonevSubmit(
    periodId = current.period.id,
    ratings = current.ratees.map { r ->
        EmonevRating(
            employeeId = r.employeeId,
            scores = current.period.criteria.associate { it.id to (draft.scores[r.employeeId]?.get(it.id) ?: 0) },
            comment = draft.comments[r.employeeId].orEmpty().trim(),
        )
    },
)

/** Rata-rata 1-5 dengan koma desimal, mis. 4,33. */
fun emonevAverage(value: Double): String = String.format(Locale.forLanguageTag("id-ID"), "%.2f", value)

private fun endsLabel(iso: String): String = runCatching { longDateLabel(LocalDate.parse(iso)) }.getOrDefault(iso)

/**
 * Layar wajib e-monev (D80): menggantikan seluruh aplikasi selama e-monev terbuka dan belum diisi. Draf
 * disimpan terenkripsi di HP sampai dikirim, lalu semua rekan dikirim sekaligus.
 */
@Composable
fun EmonevScreen(repository: Repository, onDone: () -> Unit, onBack: () -> Unit) {
    val scope = rememberCoroutineScope()
    var current by remember { mutableStateOf<EmonevCurrent?>(null) }
    var draft by remember { mutableStateOf(EmonevDraft()) }
    var loadError by remember { mutableStateOf<String?>(null) }
    var attempt by remember { mutableIntStateOf(0) }
    var confirm by remember { mutableStateOf(false) }
    var busy by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    var sent by remember { mutableStateOf(false) }
    SecureScreen()

    LaunchedEffect(attempt) {
        loadError = null
        try {
            val c = repository.emonevCurrent()
            if (c == null || c.submitted) {
                onDone()
                return@LaunchedEffect
            }
            draft = repository.emonevDraft(c.period.id) ?: EmonevDraft(periodId = c.period.id)
            current = c
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            loadError = e.toApiError().message
        }
    }

    fun update(next: EmonevDraft) {
        draft = next
        scope.launch { repository.saveEmonevDraft(next) }
    }

    fun submit(c: EmonevCurrent) {
        if (busy) return
        busy = true
        error = null
        scope.launch {
            try {
                repository.submitEmonev(emonevSubmitBody(c, draft))
                confirm = false
                sent = true
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                val err = e.toApiError()
                confirm = false
                // Sudah terkirim dari HP lain: anggap selesai.
                if (err.code == "EMONEV_ALREADY_SUBMITTED" || err.code == "EMONEV_NOT_OPEN") sent = true else error = err.message
            } finally {
                busy = false
            }
        }
    }

    Box(Modifier.fillMaxSize().background(Hc.Canvas)) {
        Column(Modifier.fillMaxSize().imePadding()) {
            FigmaHeader("E-monev", onBack)
            val c = current
            when {
                c != null -> EmonevForm(c, draft, ::update, Modifier.weight(1f))
                loadError != null -> Column(Modifier.weight(1f).padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                    StatusBanner(Tone.Danger, Icons.Filled.Lock, "E-monev belum bisa dimuat", loadError.orEmpty())
                    FigmaPrimaryButton("Coba lagi", { attempt++ })
                }
                else -> Box(Modifier.weight(1f).fillMaxWidth(), contentAlignment = Alignment.Center) {
                    Text("Memuat e-monev...", style = figmaText(14, color = Hc.InkSoft))
                }
            }
            Box(Modifier.fillMaxWidth().background(Fg.Card).navigationBarsPadding().padding(horizontal = 16.dp, vertical = 14.dp)) {
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    if (c != null) {
                        val done = emonevDoneCount(c, draft)
                        Text(
                            "$done dari ${c.ratees.size} rekan selesai dinilai",
                            style = figmaText(13, FontWeight.Medium, if (done == c.ratees.size) Hc.BrandDeep else Hc.InkSoft),
                        )
                        if (error != null) Text(error.orEmpty(), style = figmaText(13, FontWeight.Medium, Fg.Danger, lineHeight = 1.3f))
                        FigmaPrimaryButton("Kirim e-monev", { confirm = true }, enabled = done == c.ratees.size, loading = busy)
                    }
                }
            }
        }
        val c = current
        if (confirm && c != null) {
            FigmaPopup(
                icon = FigmaIcons.MessageText,
                title = "Kirim e-monev?",
                body = "Penilaian untuk ${c.ratees.size} rekan tidak bisa diubah setelah dikirim. Nama Anda tidak tercatat pada nilai maupun komentar.",
                primary = "Kirim",
                onPrimary = { submit(c) },
                secondary = "Periksa lagi",
                onSecondary = { confirm = false },
            )
        }
        if (sent) {
            FigmaPopup(
                icon = FigmaIcons.Verified,
                title = "Terima kasih",
                body = "E-monev Anda sudah terkirim. Pengajuan dan slip kembali bisa dipakai.",
                primary = "Lanjut",
                onPrimary = onDone,
                onDismiss = onDone,
            )
        }
    }
}

/**
 * Isi tab yang terkunci selama e-monev belum dikirim (D80): pengajuan dan slip. Presensi tetap terbuka.
 */
@Composable
fun EmonevLockedContent(title: String, subtitle: String, onEmonev: () -> Unit) {
    Box(Modifier.fillMaxSize().background(Hc.Canvas)) {
        Column(
            Modifier.align(Alignment.TopCenter).statusBarsPadding().then(ContentWidth).padding(start = 16.dp, end = 16.dp, top = 8.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            PageHeader(title, subtitle)
            FigmaCard {
                SoftIconTile(Icons.Filled.Lock, 56.dp)
                Text("Isi e-monev terlebih dahulu", style = figmaText(16, FontWeight.SemiBold))
                Text(
                    "Fitur ini terbuka lagi setelah e-monev periode ini Anda kirim. Presensi masuk dan pulang tetap bisa dipakai.",
                    style = figmaText(14, color = Hc.InkSoft, lineHeight = 1.5f),
                )
                FigmaPrimaryButton("Isi e-monev", onEmonev)
            }
        }
    }
}

@Composable
internal fun EmonevForm(current: EmonevCurrent, draft: EmonevDraft, onChange: (EmonevDraft) -> Unit, modifier: Modifier = Modifier) {
    LazyColumn(
        modifier.fillMaxWidth(),
        contentPadding = PaddingValues(horizontal = 12.dp, vertical = 16.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        item {
            FigmaCard(title = current.period.title, subtitle = "Isi sampai ${endsLabel(current.period.endsOn)}", gap = 10.dp) {
                if (current.period.description.isNotBlank()) {
                    Text(current.period.description, style = figmaText(14, color = Fg.TextBody, lineHeight = 1.45f))
                }
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Icon(Icons.Filled.Lock, contentDescription = null, tint = Hc.BrandDeep, modifier = Modifier.size(18.dp))
                    Text(
                        "Penilaian Anda rahasia. Rekan hanya melihat rata-rata dan komentar tanpa nama, setelah e-monev ditutup. " +
                            "Presensi tetap bisa dipakai; pengajuan dan slip terbuka lagi setelah e-monev dikirim.",
                        style = figmaText(13, color = Hc.InkSoft, lineHeight = 1.4f),
                    )
                }
            }
        }
        items(current.ratees, key = { it.employeeId }) { ratee ->
            RateeCard(current, ratee, draft, onChange)
        }
    }
}

@Composable
private fun RateeCard(current: EmonevCurrent, ratee: EmonevRatee, draft: EmonevDraft, onChange: (EmonevDraft) -> Unit) {
    val scores = draft.scores[ratee.employeeId].orEmpty()
    val done = emonevRateeDone(current, draft, ratee.employeeId)
    FigmaCard(gap = 14.dp) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            Avatar(ratee.fullName, size = 42.dp)
            Column(Modifier.weight(1f)) {
                Text(titleCaseName(ratee.fullName), style = figmaText(16, FontWeight.SemiBold), modifier = Modifier.semantics { heading() })
                Text(
                    listOfNotNull(ratee.position?.takeIf { it.isNotBlank() }, ratee.subdivisionName.takeIf { it.isNotBlank() }).joinToString(" · "),
                    style = figmaText(12, color = Hc.InkSoft),
                )
            }
            if (done) Icon(Icons.Filled.CheckCircle, contentDescription = "Selesai dinilai", tint = Hc.Brand, modifier = Modifier.size(22.dp))
        }
        current.period.criteria.forEach { c ->
            Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                Text(c.name, style = figmaText(14, FontWeight.SemiBold))
                if (c.description.isNotBlank()) Text(c.description, style = figmaText(12, color = Hc.InkSoft, lineHeight = 1.35f))
                StarPicker(scores[c.id] ?: 0, "${c.name} untuk ${ratee.fullName}") { value ->
                    onChange(draft.copy(scores = draft.scores + (ratee.employeeId to (scores + (c.id to value)))))
                }
            }
        }
        FigmaTextArea(
            label = "Komentar (opsional)",
            value = draft.comments[ratee.employeeId].orEmpty(),
            onChange = { text -> onChange(draft.copy(comments = draft.comments + (ratee.employeeId to text.take(EMONEV_COMMENT_MAX)))) },
            placeholder = "Saran atau apresiasi untuk rekan ini",
            hint = "Ditampilkan tanpa nama Anda.",
            maxLength = EMONEV_COMMENT_MAX,
        )
    }
}

/** Lima bintang besar (sentuhan 44dp) dengan arti nilai di sampingnya. */
@Composable
private fun StarPicker(value: Int, label: String, onPick: (Int) -> Unit) {
    Row(verticalAlignment = Alignment.CenterVertically) {
        (1..5).forEach { n ->
            Box(
                Modifier.size(44.dp).clip(CircleShape)
                    .clickable(role = Role.RadioButton) { onPick(n) }
                    .semantics {
                        contentDescription = "$label: $n, ${emonevScoreLabel(n)}"
                        selected = value == n
                    },
                contentAlignment = Alignment.Center,
            ) {
                Icon(Icons.Filled.Star, contentDescription = null, tint = if (n <= value) Amber else Fg.Gray300, modifier = Modifier.size(32.dp))
            }
        }
        Text(
            emonevScoreLabel(value),
            style = figmaText(13, FontWeight.Medium, if (value > 0) Hc.Ink else Hc.InkMuted),
            modifier = Modifier.padding(start = 6.dp),
        )
    }
}

/** Hasil e-monev sendiri dari periode yang sudah ditutup (D80). */
@Composable
fun EmonevResultsScreen(repository: Repository, onBack: () -> Unit) {
    var items by remember { mutableStateOf<List<EmonevMyResult>?>(null) }
    var error by remember { mutableStateOf<String?>(null) }
    var attempt by remember { mutableIntStateOf(0) }
    SecureScreen()
    LaunchedEffect(attempt) {
        error = null
        try {
            items = repository.emonevResults()
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            error = e.toApiError().message
        }
    }
    EmonevResultsContent(items, error, onRetry = { attempt++ }, onBack = onBack)
}

@Composable
fun EmonevResultsContent(results: List<EmonevMyResult>?, error: String?, onRetry: () -> Unit, onBack: () -> Unit) {
    Column(Modifier.fillMaxSize().background(Hc.Canvas)) {
        FigmaHeader("Hasil e-monev", onBack)
        LazyColumn(
            Modifier.weight(1f).fillMaxWidth(),
            contentPadding = PaddingValues(start = 12.dp, end = 12.dp, top = 12.dp, bottom = 24.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            when {
                error != null && results == null -> item {
                    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
                        StatusBanner(Tone.Danger, Icons.Filled.Lock, "Hasil belum bisa dimuat", error)
                        FigmaPrimaryButton("Coba lagi", onRetry)
                    }
                }
                results == null -> item { Text("Memuat hasil...", style = figmaText(14, color = Hc.InkSoft), modifier = Modifier.padding(8.dp)) }
                results.isEmpty() -> item {
                    FigmaCard(title = "Belum ada hasil", subtitle = "Hasil tampil setelah SDM menutup e-monev yang Anda ikuti.") {}
                }
                else -> items(results, key = { it.period.id }) { ResultCard(it) }
            }
        }
    }
}

@Composable
private fun ResultCard(r: EmonevMyResult) {
    FigmaCard(title = r.period.title, subtitle = "Dinilai ${r.raterCount} rekan", gap = 12.dp) {
        if (r.hidden || r.overall == null) {
            Text(
                "Hasil tidak ditampilkan karena penilainya kurang dari 3 orang, agar penilai tetap rahasia.",
                style = figmaText(14, color = Hc.InkSoft, lineHeight = 1.45f),
            )
            return@FigmaCard
        }
        Row(verticalAlignment = Alignment.Bottom, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            Text(emonevAverage(r.overall), style = figmaText(32, FontWeight.Bold, Hc.BrandDeep))
            Text("dari 5 · rata-rata semua aspek", style = figmaText(13, color = Hc.InkSoft), modifier = Modifier.padding(bottom = 6.dp))
        }
        r.scores.forEach { s ->
            Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Row {
                    Text(s.name, style = figmaText(14, FontWeight.Medium), modifier = Modifier.weight(1f))
                    Text(emonevAverage(s.average), style = figmaText(14, FontWeight.SemiBold))
                }
                Box(Modifier.fillMaxWidth().height(8.dp).clip(RoundedCornerShape(4.dp)).background(Hc.Field)) {
                    Box(Modifier.fillMaxHeight().fillMaxWidth((s.average / 5.0).toFloat().coerceIn(0f, 1f)).clip(RoundedCornerShape(4.dp)).background(Hc.Brand))
                }
            }
        }
        if (r.comments.isNotEmpty()) {
            Text("Komentar rekan", style = figmaText(14, FontWeight.SemiBold), modifier = Modifier.padding(top = 4.dp))
            r.comments.forEach { comment ->
                Text(
                    comment,
                    style = figmaText(14, color = Fg.TextBody, lineHeight = 1.45f),
                    modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(Hc.Field).padding(12.dp),
                )
            }
        }
    }
}
