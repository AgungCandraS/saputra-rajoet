<template>
  <div class="border border-outline rounded-lg overflow-hidden shadow-subtle bg-surface-container-lowest">
    <button
      class="w-full flex items-center justify-between px-5 py-4 text-left bg-surface-container-low hover:bg-surface-container transition-colors duration-150 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary cursor-pointer"
      :aria-expanded="isOpen"
      :aria-controls="`accordion-${id}`"
      @click="toggle"
    >
      <span class="font-display font-bold text-sm sm:text-base text-primary">{{ title }}</span>
      <ChevronDown
        class="w-4 h-4 text-on-surface-variant transition-transform duration-200"
        :class="isOpen ? 'rotate-180 text-primary' : ''"
        aria-hidden="true"
      />
    </button>

    <Transition
      name="accordion"
      @enter="onEnter"
      @after-enter="afterEnter"
      @leave="onLeave"
    >
      <div
        v-if="isOpen"
        :id="`accordion-${id}`"
        class="overflow-hidden"
      >
        <div class="px-5 py-4 border-t border-outline-variant font-body text-body-md text-on-surface-variant leading-relaxed">
          <slot />
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ChevronDown } from 'lucide-vue-next'

interface Props {
  title: string
  id: string
  defaultOpen?: boolean
}

const props = withDefaults(defineProps<Props>(), { defaultOpen: false })
const isOpen = ref(props.defaultOpen)

function toggle() {
  isOpen.value = !isOpen.value
}

// Animate height from 0 to scrollHeight
function onEnter(el: Element) {
  const element = el as HTMLElement
  element.style.height = '0'
  element.style.opacity = '0'
}

function afterEnter(el: Element) {
  const element = el as HTMLElement
  element.style.height = ''
  element.style.opacity = ''
}

function onLeave(el: Element) {
  const element = el as HTMLElement
  element.style.height = element.scrollHeight + 'px'
  // Force reflow
  void element.offsetHeight
  element.style.height = '0'
  element.style.opacity = '0'
}
</script>

<style scoped>
.accordion-enter-active {
  transition: height 0.3s var(--ease-out-soft), opacity 0.3s var(--ease-out-soft);
  overflow: hidden;
}
.accordion-leave-active {
  transition: height 0.25s var(--ease-in-out-soft), opacity 0.2s var(--ease-in-out-soft);
  overflow: hidden;
}
.accordion-enter-from {
  height: 0;
  opacity: 0;
}
.accordion-leave-to {
  height: 0;
  opacity: 0;
}
</style>
