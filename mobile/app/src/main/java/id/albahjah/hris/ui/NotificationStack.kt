package id.albahjah.hris.ui

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.pager.HorizontalPager
import androidx.compose.foundation.pager.rememberPagerState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import id.albahjah.hris.data.AppNotification
import id.albahjah.hris.data.Repository
import id.albahjah.hris.data.toApiError
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.launch

/** Jenis notifikasi pengajuan (D73); slip terbit punya banner sendiri dari daftar slip. */
val REQUEST_NOTIFICATION_TYPES = setOf("approval_pending", "request_decided", "approval_escalated")

/** Memuat notifikasi milik sendiri; dipegang [MainScreen] dan dimuat ulang setiap aplikasi kembali ke depan. */
class NotificationController(private val repository: Repository, private val scope: CoroutineScope) {
    var items by mutableStateOf<List<AppNotification>>(emptyList())
        private set

    fun refresh() {
        scope.launch {
            try {
                items = repository.notifications()
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                // Gagal memuat tidak menghalangi Beranda; daftar lama tetap dipakai.
                e.toApiError()
            }
        }
    }

    /** Notifikasi pengajuan yang belum dibaca, untuk tumpukan kartu Beranda. */
    val unreadRequests: List<AppNotification>
        get() = items.filter { it.readAt == null && it.type in REQUEST_NOTIFICATION_TYPES }

    /** Ditandai dibaca di layar lebih dulu agar kartunya langsung hilang, lalu dikirim ke server. */
    fun markRead(id: String) {
        items = items.map { if (it.id == id && it.readAt == null) it.copy(readAt = "now") else it }
        scope.launch {
            try {
                repository.readNotification(id)
            } catch (e: CancellationException) {
                throw e
            } catch (_: Exception) {
            }
        }
    }
}

/** Satu kartu di tumpukan Beranda. */
data class StackCard(val key: String, val content: @Composable () -> Unit)

/**
 * Tumpukan kartu Beranda (D73): satu kartu tampil biasa; lebih dari satu menjadi kartu yang bisa digeser
 * dengan kartu berikutnya mengintip di tepi kanan, titik penanda posisi, dan jumlahnya.
 */
@Composable
fun NotificationStack(cards: List<StackCard>, modifier: Modifier = Modifier) {
    when (cards.size) {
        0 -> return
        1 -> Box(modifier.fillMaxWidth()) { cards[0].content() }
        else -> {
            val pager = rememberPagerState { cards.size }
            Column(modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                HorizontalPager(
                    state = pager,
                    contentPadding = PaddingValues(end = 28.dp),
                    pageSpacing = 10.dp,
                    key = { cards[it].key },
                    modifier = Modifier.fillMaxWidth().semantics { contentDescription = "${cards.size} pemberitahuan, geser untuk melihat lainnya" },
                ) { page -> cards[page].content() }
                Row(
                    Modifier.fillMaxWidth().padding(horizontal = 4.dp),
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(6.dp),
                ) {
                    cards.indices.forEach { i ->
                        val active = i == pager.currentPage
                        val width by animateDpAsState(if (active) 18.dp else 6.dp, label = "dot")
                        val color by animateColorAsState(if (active) Hc.Brand else Hc.Line, label = "dotColor")
                        Box(Modifier.height(6.dp).width(width).clip(CircleShape).background(color))
                    }
                    Text(
                        "${pager.currentPage + 1} dari ${cards.size}",
                        style = figmaText(12, color = Hc.InkSoft),
                        modifier = Modifier.weight(1f).padding(start = 4.dp),
                    )
                }
            }
        }
    }
}

/** Kartu notifikasi pengajuan: menunggu persetujuan, keputusan, atau dilanjutkan ke SDM. */
@Composable
fun RequestNotificationCard(item: AppNotification, onClick: () -> Unit, modifier: Modifier = Modifier) {
    val (icon, tone) = notificationLook(item.type)
    Row(
        modifier
            .fillMaxWidth()
            .clip(CardShape)
            .background(tone.container)
            .clickable(onClickLabel = "Buka pengajuan", onClick = onClick)
            .padding(16.dp),
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Box(Modifier.size(40.dp).clip(CircleShape).background(Hc.Surface), contentAlignment = Alignment.Center) {
            Icon(icon, contentDescription = null, tint = tone.content, modifier = Modifier.size(20.dp))
        }
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text("Pengajuan", style = figmaText(12, FontWeight.SemiBold, tone.content))
            Text(item.title, style = figmaText(15, FontWeight.SemiBold, Hc.Ink, lineHeight = 1.3f), maxLines = 2, overflow = TextOverflow.Ellipsis)
            if (item.body.isNotBlank()) {
                Text(item.body, style = figmaText(13, color = Hc.InkSoft, lineHeight = 1.4f), maxLines = 2, overflow = TextOverflow.Ellipsis)
            }
        }
        Box(
            Modifier.clip(RoundedCornerShape(100.dp)).background(Hc.Danger).padding(horizontal = 8.dp, vertical = 2.dp),
        ) { Text("Baru", style = figmaText(11, FontWeight.SemiBold, Hc.Surface)) }
    }
}

private fun notificationLook(type: String): Pair<ImageVector, Tone> = when (type) {
    "approval_pending" -> FigmaIcons.NavNote to Tone.Warning
    "approval_escalated" -> FigmaIcons.NavNote to Tone.Info
    else -> FigmaIcons.NavNote to Tone.Success
}
