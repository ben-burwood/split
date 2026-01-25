<template>
    <div class="card bg-primary/15 shadow-lg">
        <div class="card-body">
            <div class="flex justify-between items-center">
                <div class="flex flex-col gap-2">
                    <h2 class="text-2xl font-bold">{{ transaction.name }}</h2>
                    <span class="text-md"
                        >{{ transaction.payer }} paid £{{ transaction.amount }} on {{ formatMonthDay(transaction.created_at) }}</span
                    >
                </div>
                <div class="flex flex-col items-end" :class="borrowed ? 'text-red-500' : 'text-green-500'">
                    <span>{{ borrowed ? "borrowed" : "lent" }}</span>
                    <span class="text-xl">£{{ splitAmount }}</span>
                </div>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { Person } from "@/utils/person";
import { Transaction, formatMonthDay } from "@/utils/transaction";

const props = defineProps<{
    currentPerson: Person;
    transaction: Transaction;
}>();

const borrowed = computed(() => {
    return props.transaction.payer !== props.currentPerson.slug;
});
const splitAmount = computed(() => {
    return props.transaction.amount * (props.transaction.split / 100);
});
</script>
