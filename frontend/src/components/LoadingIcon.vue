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
    const size = props.size == "large" ? 16 : 5;
    const borderSize = props.size == "large" ? 4 : 2;

    return `animate-spin rounded-full h-${size} w-${size} border-${borderSize} border-solid border-blue-400 border-t-transparent`;
});
</script>

<template>
    <div :class="classList"></div>
</template>
