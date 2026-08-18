<template>
  <div class="min-h-screen flex flex-col bg-background text-on-surface">
    <AppHeader />
    <main class="flex-1">
      <slot />
    </main>
    <AppFooter />
    <FloatingWhatsApp />
    <AppToast />
  </div>
</template>
