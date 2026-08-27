<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  confirmRecovered,
  getProviderTransferPlaylist,
  getTransferJob,
  listProviderTransferPlaylists,
  retryUnmatched,
  serviceLabel,
  startTransferJob,
  type MusicService,
  type PlaylistSummary,
  type RecoveredTrack,
  type RetryPreview,
  type SourcePlaylist,
  type TransferJob,
} from '../api/client'
import { useProviderConnections } from '../composables/useProviderConnections'

const providers = useProviderConnections()
const sourceService = ref<MusicService>('spotify')
const destinationService = computed<MusicService>(() =>
  sourceService.value === 'spotify' ? 'apple_music' : 'spotify',
)
const playlists = ref<PlaylistSummary[]>([])
const selected = ref<Record<string, boolean>>({})
const previews = ref<Record<string, SourcePlaylist>>({})
const job = ref<TransferJob | null>(null)
const retryPreview = ref<RetryPreview | null>(null)
const loading = ref(false)
const error = ref('')

const selectedIds = computed(() => playlists.value.filter((p) => selected.value[p.id]).map((p) => p.id))
const canChoose = computed(() => providers.isConnected(sourceService.value))
const canMove = computed(
  () =>
    selectedIds.value.length > 0 &&
    providers.isConnected(sourceService.value) &&
    providers.isConnected(destinationService.value),
)
const missingConnectionLabel = computed(() => {
  const missing = providers.missingServices([sourceService.value, destinationService.value])
  return missing.map(serviceLabel).join(' and ')
})
const jobResults = computed(() => job.value?.items.map((item) => item.result).filter((result) => result?.playlist_url) || [])
const hasUnmatched = computed(() => jobResults.value.some((result) => result.unmatched_tracks.length > 0))

onMounted(() => {
  if (canChoose.value) loadPlaylists()
})

async function connect(service: MusicService) {
  error.value = ''
  loading.value = true
  try {
    if (service === 'spotify') {
      await providers.connectSpotify('/transfer')
      return
    }
    await providers.connectApple()
    if (canChoose.value) await loadPlaylists()
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    loading.value = false
  }
}

async function swapDirection() {
  sourceService.value = destinationService.value
  selected.value = {}
  previews.value = {}
  job.value = null
  retryPreview.value = null
  if (canChoose.value) await loadPlaylists()
}

async function loadPlaylists() {
  error.value = ''
  loading.value = true
  try {
    const res = await listProviderTransferPlaylists(sourceService.value)
    playlists.value = res.playlists
  } catch (e) {
    playlists.value = []
    error.value = (e as Error).message
  } finally {
    loading.value = false
  }
}

async function togglePlaylist(id: string) {
  selected.value = { ...selected.value, [id]: !selected.value[id] }
  if (selected.value[id] && !previews.value[id]) {
    try {
      previews.value = {
        ...previews.value,
        [id]: await getProviderTransferPlaylist(sourceService.value, id),
      }
    } catch (e) {
      error.value = (e as Error).message
    }
  }
}

function toggleAll() {
  const allSelected = selectedIds.value.length === playlists.value.length
  selected.value = allSelected
    ? {}
    : Object.fromEntries(playlists.value.map((playlist) => [playlist.id, true]))
}

async function moveSelected() {
  if (!canMove.value) {
    error.value = `Connect ${missingConnectionLabel.value} before moving playlists.`
    return
  }
  error.value = ''
  loading.value = true
  retryPreview.value = null
  try {
    job.value = await startTransferJob(sourceService.value, destinationService.value, selectedIds.value)
    if (job.value.status === 'queued' || job.value.status === 'running') {
      job.value = await getTransferJob(job.value.id)
    }
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    loading.value = false
  }
}

async function retryMissing() {
  if (!jobResults.value.length) return
  loading.value = true
  error.value = ''
  try {
    retryPreview.value = await retryUnmatched(jobResults.value)
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    loading.value = false
  }
}

async function confirmRecoveredTracks() {
  const recovered: RecoveredTrack[] = retryPreview.value?.recovered || []
  if (!recovered.length) return
  loading.value = true
  error.value = ''
  try {
    retryPreview.value = await confirmRecovered(recovered)
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <section>
    <div class="gt-tape-title">Dub a playlist</div>
    <p class="gt-sub gt-screen-sub">Copy playlists from one service to the other. Nothing gets deleted.</p>

    <div class="gt-transfer-grid">
      <button
        class="gt-panel gt-transfer-panel gt-transfer-choice"
        type="button"
        @click="connect(sourceService)"
      >
        <div class="gt-panel__label">FROM {{ serviceLabel(sourceService).toUpperCase() }}</div>
        <p class="gt-panel__item">{{ providers.isConnected(sourceService) ? 'Connected' : 'Tap to connect source.' }}</p>
      </button>
      <button class="gt-swap-btn" type="button" @click="swapDirection">⇄</button>
      <button
        class="gt-panel gt-transfer-panel gt-transfer-choice"
        type="button"
        @click="connect(destinationService)"
      >
        <div class="gt-panel__label">TO {{ serviceLabel(destinationService).toUpperCase() }}</div>
        <p class="gt-panel__item">{{ providers.isConnected(destinationService) ? 'Connected' : 'Tap to connect destination.' }}</p>
      </button>
    </div>

    <p v-if="error" class="gt-panel gt-screen-message" role="alert">{{ error }}</p>

    <section v-if="canChoose" class="gt-search-results">
      <div class="gt-provider-strip__head">
        <span>{{ selectedIds.length }} OF {{ playlists.length }} SELECTED</span>
        <button class="gt-small-link" type="button" @click="toggleAll">
          {{ selectedIds.length === playlists.length && playlists.length ? 'clear all' : 'select all' }}
        </button>
      </div>
      <p v-if="!loading && playlists.length === 0" class="gt-empty-note">No playlists found.</p>
      <button
        v-for="playlist in playlists"
        :key="playlist.id"
        type="button"
        class="gt-result-card"
        :class="{ 'gt-result-card--active': selected[playlist.id] }"
        @click="togglePlaylist(playlist.id)"
      >
        <span>
          <span class="gt-result-card__name">{{ playlist.name }}</span>
          <span class="gt-result-card__meta">{{ playlist.track_count }} songs</span>
        </span>
        <span class="gt-result-arrow">{{ selected[playlist.id] ? '✓' : '→' }}</span>
      </button>
    </section>

    <section v-if="selectedIds.length" class="gt-panel gt-result-panel">
      <div class="gt-panel__label">PREVIEW</div>
      <div v-for="id in selectedIds" :key="id" class="gt-panel__item">
        {{ previews[id]?.name || playlists.find((p) => p.id === id)?.name }} ·
        {{ previews[id]?.tracks.length || playlists.find((p) => p.id === id)?.track_count || 0 }} songs
      </div>
      <button class="gt-btn gt-btn--block" type="button" :disabled="loading" @click="moveSelected">
        {{ loading ? 'MOVING…' : `MOVE ${selectedIds.length} PLAYLIST${selectedIds.length === 1 ? '' : 'S'} →` }}
      </button>
    </section>

    <section v-if="job" class="gt-panel gt-result-panel">
      <div class="gt-panel__label">{{ job.status.toUpperCase() }} · {{ job.progress }}%</div>
      <div v-for="item in job.items" :key="item.source_playlist_id" class="gt-job-row">
        <span>{{ item.source_playlist_name || item.source_playlist_id }}</span>
        <span>{{ item.status }} · {{ item.progress }}%</span>
      </div>
      <div v-for="item in job.items" :key="`${item.source_playlist_id}-result`" class="gt-panel__item">
        <template v-if="item.result?.playlist_url">
          {{ item.result.matched_tracks.length }} moved ·
          <a :href="item.result.playlist_url" target="_blank" rel="noopener">open</a>
        </template>
        <template v-else-if="item.error">{{ item.error }}</template>
      </div>
      <button v-if="hasUnmatched" class="gt-btn gt-btn--block" type="button" :disabled="loading" @click="retryMissing">
        RETRY UNMATCHED →
      </button>
    </section>

    <section v-if="retryPreview" class="gt-panel gt-result-panel">
      <div class="gt-panel__label">RECOVERED MATCHES</div>
      <div v-for="track in retryPreview.recovered" :key="`${track.service}-${track.original_title}`" class="gt-panel__item">
        {{ track.original_title }} → {{ track.track.title }}
      </div>
      <button
        v-if="retryPreview.recovered.length"
        class="gt-btn gt-btn--block"
        type="button"
        :disabled="loading"
        @click="confirmRecoveredTracks"
      >
        ADD RECOVERED SONGS →
      </button>
      <template v-if="retryPreview.unresolved.length">
        <div class="gt-panel__label">STILL UNRESOLVED</div>
        <div v-for="title in retryPreview.unresolved" :key="title" class="gt-panel__item">· {{ title }}</div>
      </template>
    </section>
  </section>
</template>
