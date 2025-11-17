<script setup lang="ts">
const props = withDefaults(
    defineProps<{
        label: string;
        title?: string;
        type?: "primary" | "secondary" | "tertiary";
    }>(),
    {
        title: "",
        type: "secondary",
    },
);

const types = {
    primary: [
        "p-2",
        "bg-indigo-500",
        "hover:bg-indigo-600",
        "text-white",
        "rounded-md",
        "shadow-sm",
        "transition",
        "duration-150",
        "ease-in-out",
        "flex-shrink-0",
    ],
    secondary: [
        "px-4",
        "py-2",
        "rounded-md",
        "font-medium",
        "bg-indigo-50",
        "text-indigo-700",
        "hover:bg-indigo-100",
    ],
    tertiary: [
        "px-4",
        "py-2",
        "rounded-md",
        "font-medium",
        "border",
        "border-indigo-600",
        "text-indigo-600",
        "hover:bg-indigo-50",
        "focus:outline-none",
        "focus:ring-2",
        "focus:ring-indigo-500",
        "focus:ring-offset-2",
    ],
};
</script>

<template>
    <button :class="types[props.type]" v-title="props.title">
        {{ props.label }}
    </button>
</template>
