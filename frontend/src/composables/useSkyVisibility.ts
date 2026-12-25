import { ref, watch, type Ref } from 'vue'

// The membership canvas and the dashboard banner only animate while visible.
export function useSkyVisibility(target: Ref<HTMLElement | null>, enabled = () => true) {
  const visible = ref(false)
  watch([target, enabled], ([element, active], _, cleanup) => {
    visible.value = false
    if (!element || !active || typeof IntersectionObserver === 'undefined') return
    let inView = false
    const update = () => { visible.value = inView && !document.hidden }
    const observer = new IntersectionObserver(entries => {
      inView = entries[entries.length - 1].isIntersecting
      update()
    }, { rootMargin: '-65px 0px 0px' }) // The sticky console header covers this strip.
    observer.observe(element)
    document.addEventListener('visibilitychange', update)
    cleanup(() => {
      observer.disconnect()
      document.removeEventListener('visibilitychange', update)
    })
  }, { flush: 'post' })
  return visible
}
