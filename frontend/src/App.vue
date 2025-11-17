<script lang="ts" setup>
import AppBar from "./components/AppBar.vue";
import Info from "./components/Info.vue";
</script>

<template>
    <AppBar />

    <div class="flex flex-col items-center p-8 bg-gray-50 min-h-screen">
        <div class="w-full max-w-md mt-10 bg-white p-6 rounded-lg shadow-xl">
            <h2 class="text-xl font-semibold text-gray-800 mb-4">
                Enter your GitHub token
            </h2>

            <Info
                text="Note: this will not be stored, it will only be used for READ-only
            API calls during this session."
            />

            <div class="flex space-x-3">
                <input
                    type="text"
                    placeholder="Your token..."
                    class="flex-grow appearance-none rounded-md border border-gray-300 px-4 py-2 text-base text-gray-700 placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition duration-150 ease-in-out"
                    aria-label="Access Token"
                />

                <button
                    type="submit"
                    class="inline-flex items-center justify-center rounded-md border border-transparent bg-indigo-500 px-4 py-2 text-base font-medium text-white shadow-sm hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:ring-offset-2 transition duration-150 ease-in-out"
                >
                    Start
                </button>
            </div>
        </div>
    </div>
</template>

<style></style>
