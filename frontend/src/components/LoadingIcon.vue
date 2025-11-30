<script setup lang="ts">
import { computed } from "vue";

const props = withDefaults(
    defineProps<{
        size?: "small" | "large";
    }>(),
    {
        size: "large",
    },
);

const classList = computed(() => {
    const largeIconClass = 'animate-spin rounded-full h-16 w-16 border-4 border-solid border-blue-400 border-t-transparent';
    const smallIconClass = 'animate-spin rounded-full h-5 w-5 border-3 border-solid border-blue-400 border-t-transparent';

    return props.size === 'large' ? largeIconClass : smallIconClass;
});
</script>

<template>
    <div :class="classList"></div>
</template>
