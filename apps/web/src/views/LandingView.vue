<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { consumeOAuthError } from '../api/client'
import { useProviderConnections } from '../composables/useProviderConnections'

const router = useRouter()
const error = ref('')
const oauthBanner = ref('')
const connecting = ref(false)
const connectingApple = ref(false)
const providers = useProviderConnections()

onMounted(() => {
  const code = consumeOAuthError()
  if (code) {
    oauthBanner.value =
      code === 'profile_error'
        ? 'We could not retrieve your Spotify profile. Please try again.'
        : 'OAuth handshake failed. Please try connecting your Spotify account again.'
  }
})

// Mobile Safari aborts in-flight fetches started by overlapping taps, which
// surfaces as a "Load failed" TypeError — connecting guards against firing a
// second request while one is already pending. One retry covers a transient
// network blip on the live (non-prefetched) path.
async function connectSpotify() {
  oauthBanner.value = ''
  if (connecting.value) return
  connecting.value = true
  try {
    await providers.connectSpotify('/')
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    connecting.value = false
  }
}

async function connectApple() {
  oauthBanner.value = ''
  if (connectingApple.value) return
  connectingApple.value = true
  try {
    await providers.connectApple()
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    connectingApple.value = false
  }
}
</script>

<template>
  <section>
    <p v-if="oauthBanner" class="gt-panel gt-screen-message" role="alert">{{ oauthBanner }}</p>
    <p v-if="error" class="gt-panel gt-screen-message" role="alert">{{ error }}</p>

    <div class="gt-cassette gt-hero-cassette">
      <div class="gt-cassette__label">
        <div class="gt-cassette-head">
          <span class="gt-cassette__name">Gigtape</span>
          <span class="gt-side">SIDE A</span>
        </div>
        <div class="gt-cassette__divider"></div>
        <div class="gt-cassette__reels">
          <div class="gt-reel"><div class="gt-reel__hub"></div></div>
          <div class="gt-reel gt-reel--fast"><div class="gt-reel__hub"></div></div>
        </div>
      </div>
    </div>

    <h1 class="gt-h1 gt-landing-title">Make the tape<br />before the show.</h1>
    <p class="gt-sub">
      Turn any band's live setlist into a playlist — Spotify, Apple Music, or both. ♪
    </p>

    <button class="gt-btn gt-hero-action" type="button" @click="router.push('/search')">
      Find a show →
    </button>

    <button class="gt-link gt-link--hand gt-plain-link gt-festival-link" type="button" @click="router.push('/festival')">
      Going to a festival? Make the whole lineup →
    </button>

    <div class="gt-provider-strip">
      <div class="gt-provider-strip__head">
        <span>WHERE YOUR TAPES GO</span>
        <span>{{ providers.connectedCount.value ? `${providers.connectedCount.value} CONNECTED` : 'NONE CONNECTED' }}</span>
      </div>
      <button
        class="gt-provider-row gt-provider-row--spotify"
        type="button"
        :disabled="connecting || providers.hasSpotify.value"
        @click="connectSpotify"
      >
        <span>Spotify</span>
        <span>{{ providers.hasSpotify.value ? 'CONNECTED ✓' : 'TAP TO CONNECT' }}</span>
      </button>
      <button
        class="gt-provider-row gt-provider-row--apple"
        type="button"
        :disabled="connectingApple || providers.hasAppleMusic.value"
        @click="connectApple"
      >
        <span>Apple Music</span>
        <span>{{ providers.hasAppleMusic.value ? 'CONNECTED ✓' : 'TAP TO CONNECT' }}</span>
      </button>
      <p class="gt-provider-hint">
        {{ providers.connectedCount.value ? 'Connected. Tapes can be written there.' : "You don't have to connect now. We'll ask when the tape is ready." }}
      </p>
    </div>

    <button class="gt-link gt-link--hand gt-plain-link gt-festival-link" type="button" @click="router.push('/transfer')">
      Dub playlists between services →
    </button>

    <div class="gt-footer-note">
      NO ACCOUNT STORED · NOTHING SAVED · IN &amp; OUT<br />
      SETLIST DATA PROVIDED BY SETLIST.FM
    </div>
  </section>
</template>
