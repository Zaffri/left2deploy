<script setup lang="ts">
import { ref } from "vue";

const reportInfo = ref([
    {
        ticket: "ABC-103",
        codebases: ["codebase-one", "codebase-two"],
        breakingChanges: [
            "Requires data migration - see ticket",
            "New environment variables",
        ],
    },
    {
        ticket: "ABC-107",
        codebases: ["codebase-one"],
        breakingChanges: [],
    },
    {
        ticket: "ABC-108",
        codebases: ["codebase-two"],
        breakingChanges: [],
    },
    {
        ticket: "ABC-108",
        codebases: ["codebase-one"],
        breakingChanges: [],
    },
]);
</script>

<template>
    <div class="w-full">
        <div class="pt-4">
            <div class="p-4 mt-6 bg-white shadow-lg rounded-lg">
                <h2 class="text-xl font-bold mb-4 text-gray-800">
                    All tickets
                </h2>

                <span
                    v-for="report in reportInfo"
                    class="ml-4 text-xs font-medium text-indigo-100 bg-indigo-500 px-2 py-0.5 rounded-full"
                >
                    {{ report.ticket }}
                </span>
            </div>

            <div class="p-4 mt-6 bg-white shadow-lg rounded-lg">
                <h2 class="text-xl font-bold mb-4 text-gray-800">Breakdown</h2>

                <div class="space-y-3">
                    <div
                        v-for="report in reportInfo"
                        class="p-3 bg-gray-50 border border-gray-200 rounded-md"
                    >
                        <div>
                            <div class="flex justify-between font-semibold">
                                <div class="text-indigo-600">
                                    {{ report?.ticket }}
                                </div>
                                <div class="ml-4 text-gray-400">
                                    {{ report.codebases.join(", ") }}
                                </div>
                            </div>
                            <div class="mt-1 text-sm text-gray-600">
                                <div v-if="report.breakingChanges.length === 0">
                                    No breaking changes
                                </div>
                                <div
                                    v-for="(
                                        breakingChange, index
                                    ) in report.breakingChanges"
                                >
                                    <span class="font-medium"
                                        >Breaking change:</span
                                    >
                                    {{ breakingChange }}
                                    <hr
                                        v-if="
                                            report.breakingChanges.length !==
                                            index + 1
                                        "
                                        class="border-t border-gray-300 my-3"
                                    />
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>
</template>
