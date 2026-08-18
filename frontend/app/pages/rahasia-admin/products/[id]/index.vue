<script setup lang="ts">
definePageMeta({ layout: 'admin' })
const route = useRoute()
await navigateTo(`/rahasia-admin/products/${route.params.id}/edit`, { replace: true })
</script>
