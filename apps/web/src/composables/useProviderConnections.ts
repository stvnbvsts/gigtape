import { computed, ref } from 'vue'
import {
  connectAppleMusic,
  getAuthUrl,
  getServiceSessionId,
  type MusicService,
} from '../api/client'

const spotifySession = ref('')
const appleMusicSession = ref('')

export function useProviderConnections() {
  const refresh = () => {
    spotifySession.value = getServiceSessionId('spotify')
    appleMusicSession.value = getServiceSessionId('apple_music')
  }

  refresh()

  const hasSpotify = computed(() => !!spotifySession.value)
  const hasAppleMusic = computed(() => !!appleMusicSession.value)
  const connectedCount = computed(() => (hasSpotify.value ? 1 : 0) + (hasAppleMusic.value ? 1 : 0))

  async function connectSpotify(returnPath = window.location.pathname) {
    localStorage.setItem('gigtape_post_spotify_auth_path', returnPath)
    const { auth_url } = await getAuthUrl()
    window.location.href = auth_url
  }

  async function connectApple() {
    await connectAppleMusic()
    refresh()
  }

  function isConnected(service: MusicService) {
    return service === 'apple_music' ? hasAppleMusic.value : hasSpotify.value
  }

  function missingServices(services: MusicService[]) {
    return services.filter((service) => !isConnected(service))
  }

  return {
    spotifySession,
    appleMusicSession,
    hasSpotify,
    hasAppleMusic,
    connectedCount,
    refresh,
    connectSpotify,
    connectApple,
    isConnected,
    missingServices,
  }
}
