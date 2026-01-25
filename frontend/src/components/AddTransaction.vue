<template>
    <form class="card px-2 py-4" @submit.prevent="submitForm">
        <label class="label">Description</label>
        <input v-model="name" type="text" placeholder="e.g. Dinner" class="input w-full" required />

        <label class="label mt-5">Amount (GBP)</label>
        <label class="label"
            >£
            <input v-model.number="amount" type="number" min="0" max="2000" step="0.01" placeholder="0.00" class="input validator w-full" required />
        </label>

        <label class="label mt-5">Payer</label>
        <select class="select" v-model="payer">
            <option disabled selected>Select Payer</option>
            <option v-for="person in persons" :key="person.slug" :value="person.slug">{{ person.name }}</option>
        </select>

        <label class="label mt-5">Percentage Split (Payer Pays)</label>
        <label class="label"
            >%
            <div class="flex w-full items-center gap-2">
                <input v-model.number="split" type="range" min="0" max="100" step="1" class="range range-neutral w-3/4" required />
                <input v-model.number="split" type="number" min="0" max="100" step="1" class="input validator w-1/4" required />
            </div>
        </label>

        <button class="btn btn-primary w-full mt-5" type="submit">Add Transaction</button>
    </form>
</template>

<script setup lang="ts">
import { ref } from "vue";
import { SERVER_URL } from "@/main";
import { Person } from "@/utils/Person";

const name = ref("");
const amount = ref<number | null>(null);
const split = ref(50);
const payer = ref("");

defineProps<{
    persons: Person[];
}>();

const emit = defineEmits("added");

function submitForm() {
    if (!name.value || !amount.value || !split.value || !payer.value) return;

    try {
        fetch(`${SERVER_URL}/transactions/create`, {
            method: "POST",
            headers: {
                "Content-Type": "application/json",
            },
            body: JSON.stringify({ name: name.value, payer: payer.value, amount: amount.value, split: split.value }),
        });
        emit("added");
        name.value = "";
        payer.value = "";
        amount.value = null;
        split.value = 50;
    } catch (error) {
        alert("An error occurred while adding the Transaction");
    }
}
</script>
