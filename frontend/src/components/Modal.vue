<script setup lang="ts">
import { useModalStore } from "../stores/modal";
import ModalAddRepo from "./ModalAddRepo.vue";
import { computed } from "vue";

const modalStore = useModalStore();

const modalComponents = {
    ModalAddRepo,
};

const targetComponent = computed(() => {
    if (modalStore.componentName) {
        return modalComponents[modalStore.componentName];
    }
    return null;
});
</script>

<template>
    <div
        v-if="modalStore.active"
        class="fixed inset-0 z-50 flex items-center justify-center bg-gray-800/50"
    >
        <div
            class="bg-white rounded-lg shadow-2xl max-w-sm w-full p-4 transform transition-all"
        >
            <component :is="targetComponent"></component>
        </div>
    </div>
</template>
