<script lang="ts" setup>
import AppBar from "./components/AppBar.vue";
import Modal from "./components/Modal.vue";
import { useConfigStore } from "./stores/config";
import Setup from "./views/Setup.vue";

const store = useConfigStore();
</script>

<template>
    <AppBar />
    <Modal />

    <div class="flex flex-col items-center p-8 bg-gray-50 min-h-screen">
        <Setup v-if="!store.githubToken" />
        <router-view v-else></router-view>
    </div>
</template>

<style></style>
