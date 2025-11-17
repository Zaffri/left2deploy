<script setup lang="ts">
const props = defineProps<{ text: string }>();
</script>

<template>
    <div
        class="mt-2 mb-4 flex items-center p-3 bg-blue-50 rounded-lg text-xs text-blue-700 border border-blue-200"
    >
        <svg
            class="h-5 w-5 mr-2 shrink-0 text-blue-500"
            fill="none"
            viewBox="0 0 24 24"
            stroke-width="1.5"
            stroke="currentColor"
            aria-hidden="true"
        >
            <path
                stroke-linecap="round"
                stroke-linejoin="round"
                d="M12 9v3.75m9-.75a9 9 0 11-18 0 9 9 0 0118 0zm-9 3.75h.008v.008H12v-.008z"
            />
        </svg>

        <span>
            {{ props.text }}
        </span>
    </div>
</template>
