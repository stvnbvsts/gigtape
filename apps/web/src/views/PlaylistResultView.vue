<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  confirmRecovered,
  retryUnmatched,
  serviceLabel,
  toSpotifyAppURI,
  type MultiProviderPlaylistResponse,
  type ProviderPlaylistResult,
  type RecoveredTrack,
  type RetryPreview,
} from '../api/client'

const results = ref<ProviderPlaylistResult[]>([])
const retryPreview = ref<RetryPreview | null>(null)
const loading = ref(false)
const error = ref('')

onMounted(() => {
  const raw = sessionStorage.getItem('gigtape_last_result')
  if (!raw) return
  const parsed = JSON.parse(raw) as MultiProviderPlaylistResponse | ProviderPlaylistResult
  results.value = 'results' in parsed ? parsed.results : [parsed]
})

const hasResults = computed(() => results.value.length > 0)
const unmatchedResults = computed(() => results.value.filter((r) => r.unmatched_tracks.length > 0))
const hasUnmatched = computed(() => unmatchedResults.value.length > 0)
const headline = computed(() => {
  const count = results.value.reduce((sum, r) => sum + r.matched_tracks.length, 0)
  return `${count} songs added across ${results.value.length} ${results.value.length === 1 ? 'service' : 'services'}.`
})

function appURI(result: ProviderPlaylistResult) {
  return result.service === 'spotify' ? toSpotifyAppURI(result.playlist_url) : null
}

async function retryMissing() {
  loading.value = true
  error.value = ''
  try {
    retryPreview.value = await retryUnmatched(unmatchedResults.value)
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
    for (const recoveredTrack of retryPreview.value.recovered) {
      const target = results.value.find(
        (r) => r.service === recoveredTrack.service && r.playlist_id === recoveredTrack.playlist_id,
      )
      if (!target) continue
      target.recovered_tracks = [...(target.recovered_tracks || []), recoveredTrack]
      target.unmatched_tracks = target.unmatched_tracks.filter((title) => title !== recoveredTrack.original_title)
      target.matched_tracks = [...target.matched_tracks, recoveredTrack.track]
    }
    sessionStorage.setItem('gigtape_last_result', JSON.stringify({ results: results.value }))
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <section class="gt-center">
    <template v-if="hasResults">
      <div class="gt-result-eyebrow">★ your tape is ready ★</div>

      <div class="gt-cassette gt-result-cassette">
        <div class="gt-cassette__label">
          <div class="gt-cassette-head">
            <span class="gt-cassette__name">
              Gigtape<br />
              <span class="gt-cassette-subtitle">live · setlist mix</span>
            </span>
            <span class="gt-side">SIDE A</span>
          </div>
          <div class="gt-cassette__divider"></div>
          <div class="gt-cassette__reels">
            <div class="gt-reel"><div class="gt-reel__hub"></div></div>
            <div class="gt-reel gt-reel--fast"><div class="gt-reel__hub"></div></div>
          </div>
        </div>
      </div>

      <p class="gt-result-copy">{{ headline }}</p>
      <p v-if="error" class="gt-panel gt-screen-message" role="alert">{{ error }}</p>

      <div class="gt-provider-results">
        <section
          v-for="result in results"
          :key="`${result.service}-${result.playlist_id || result.playlist_url}`"
          class="gt-panel gt-result-panel"
          :class="result.service === 'spotify' ? 'gt-provider-card--spotify' : 'gt-provider-card--apple'"
        >
          <div class="gt-panel__label">{{ serviceLabel(result.service).toUpperCase() }}</div>
          <p class="gt-panel__item">
            {{ result.matched_tracks.length }} songs added.
            <span v-if="result.unmatched_tracks.length">{{ result.unmatched_tracks.length }} still unmatched.</span>
          </p>
          <a
            v-if="appURI(result)"
            class="gt-btn gt-btn--spotify gt-result-open"
            :href="appURI(result) || undefined"
          >
            ▸ Open in Spotify
          </a>
          <a
            v-else
            class="gt-btn gt-result-open"
            :class="result.service === 'apple_music' ? 'gt-btn--apple' : 'gt-btn--spotify'"
            :href="result.playlist_url"
            target="_blank"
            rel="noopener"
          >
            ▸ Open in {{ serviceLabel(result.service) }}
          </a>
          <div v-if="result.unmatched_tracks.length" class="gt-miss-list">
            <div v-for="(title, i) in result.unmatched_tracks" :key="`${title}-${i}`">· {{ title }}</div>
          </div>
        </section>
      </div>

      <section v-if="hasUnmatched" class="gt-panel gt-result-panel">
        <div class="gt-panel__label">UNMATCHED TRACKS</div>
        <button class="gt-btn gt-btn--block" type="button" :disabled="loading" @click="retryMissing">
          {{ loading ? 'RETRYING…' : 'RETRY THESE →' }}
        </button>
      </section>

      <section v-if="retryPreview" class="gt-panel gt-result-panel">
        <div class="gt-panel__label">RECOVERED MATCHES</div>
        <p v-if="retryPreview.recovered.length === 0" class="gt-panel__item">No automatic matches found.</p>
        <div v-for="track in retryPreview.recovered" :key="`${track.service}-${track.original_title}`" class="gt-panel__item">
          {{ track.original_title }} → {{ track.track.title }} · {{ serviceLabel(track.service) }}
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

      <p class="gt-result-signoff">Now go. Pass it on. ♪</p>
      <router-link class="gt-link" to="/">make another tape</router-link>
    </template>
    <template v-else>
      <p class="gt-empty-note">No result to show.</p>
      <router-link class="gt-link" to="/">start again</router-link>
    </template>
  </section>
</template>
