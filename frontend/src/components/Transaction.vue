<template>
    <div class="card bg-base-100 shadow-lg border">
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
                    <span class="text-xl">£{{ amountDue }}</span>
                </div>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import type { Person } from "@/utils/person";
import type { Transaction } from "@/utils/transaction";
import { formatMonthDay, calculateAmountDue } from "@/utils/transaction";

const props = defineProps<{
    currentPerson: Person;
    transaction: Transaction;
}>();

const borrowed = computed(() => props.transaction.payer !== props.currentPerson.slug);
const amountDue = computed(() => calculateAmountDue(props.transaction));
</script>
