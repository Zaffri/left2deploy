<script lang="ts" setup>
import AppBar from "./components/AppBar.vue";
</script>

<template>
    <AppBar />

    <div class="flex flex-col items-center p-8 bg-gray-50 min-h-screen">
        <router-view></router-view>
    </div>
</template>

<style></style>
