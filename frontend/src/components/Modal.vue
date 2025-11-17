<script setup lang="ts">
import Button from "./Button.vue";
</script>

<template>
    <div
        class="fixed inset-0 z-50 flex items-center justify-center bg-gray-800/50"
    >
        <div
            class="bg-white rounded-lg shadow-2xl max-w-sm w-full p-4 transform transition-all"
        >
            <h3 class="text-lg font-semibold text-gray-800 mb-3">
                Quick Search
            </h3>

            <div class="mb-4">
                <input
                    type="text"
                    placeholder="Search..."
                    class="w-full p-2 border border-gray-300 rounded-md focus:ring-indigo-500 focus:border-indigo-500 text-sm"
                />
            </div>

            <div class="flex justify-end space-x-2">
                <Button label="Cancel" />
                <Button label="Add" type="primary" />
            </div>
        </div>
    </div>
</template>
