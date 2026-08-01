<template>
    <div class="min-h-screen min-w-screen bg-base-200">
        <ThemeSwitcher class="absolute top-4 right-4" />

        <div class="flex flex-col items-center justify-center p-5 w-full max-w-lg mx-auto">
            <h1 class="text-4xl font-bold">Split</h1>

            <!-- Add new Transaction -->
            <div class="fab">
                <button class="btn btn-lg btn-circle btn-accent" onclick="add_transaction_modal.showModal()">
                    <svg
                        aria-label="New"
                        xmlns="http://www.w3.org/2000/svg"
                        fill="none"
                        viewBox="0 0 24 24"
                        stroke-width="2"
                        stroke="currentColor"
                        class="size-6"
                    >
                        <path stroke-linecap="round" stroke-linejoin="round" d="M12 4.5v15m7.5-7.5h-15" />
                    </svg>
                </button>
            </div>
            <dialog ref="transactionModal" id="add_transaction_modal" class="modal">
                <div class="modal-box">
                    <h3 class="text-lg font-bold">Add a new Transaction</h3>
                    <AddTransaction :persons="persons" @added="transactionAdded" />
                </div>
                <form method="dialog" class="modal-backdrop">
                    <button>close</button>
                </form>
            </dialog>

            <div class="absolute top-4 left-4 flex items-center gap-2">
                <select v-if="persons.length > 0" class="select select-ghost text-xl" v-model="selectedPerson">
                    <option disabled selected>Select Person</option>
                    <option v-for="person in persons" :key="person.slug" :value="person">{{ person.name }}</option>
                </select>
                <button class="btn btn-ghost btn-sm" onclick="manage_persons_modal.showModal()">Manage People</button>
            </div>
            <dialog id="manage_persons_modal" class="modal">
                <div class="modal-box">
                    <h3 class="text-lg font-bold">Manage People</h3>
                    <ManagePersons :persons="persons" @updated="fetchPersons" />
                </div>
                <form method="dialog" class="modal-backdrop">
                    <button>close</button>
                </form>
            </dialog>
            <div v-if="selectedPerson && owedAmount" class="mt-5 text-xl">
                {{ owedAmount > 0 ? "You are owed:" : "You owe:" }}
                <span :class="owedAmount > 0 ? 'text-green-500' : 'text-red-500'">£{{ Math.abs(owedAmount) }}</span>
            </div>

            <!-- Transaction List -->
            <div v-if="selectedPerson" class="flex flex-col w-full mt-5 gap-2">
                <TransactionItem
                    v-for="transaction in transactions"
                    :key="transaction.uuid"
                    :transaction="transaction"
                    :currentPerson="selectedPerson"
                />
            </div>

            <!-- Error Toast -->
            <div v-if="errorMessage" role="alert" class="alert alert-error fixed bottom-10">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 shrink-0 stroke-current" fill="none" viewBox="0 0 24 24">
                    <path
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        stroke-width="2"
                        d="M10 14l2-2m0 0l2-2m-2 2l-2-2m2 2l2 2m7-2a9 9 0 11-18 0 9 9 0 0118 0z"
                    />
                </svg>
                {{ errorMessage }}
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from "vue";
import AddTransaction from "@/components/AddTransaction.vue";
import ManagePersons from "@/components/ManagePersons.vue";
import TransactionItem from "@/components/Transaction.vue";
import { calculateAmountDue } from "@/utils/transaction";
import type { Transaction } from "@/utils/transaction";
import type { Person } from "@/utils/person";
import ThemeSwitcher from "@/components/ThemeSwitcher.vue";
import { SERVER_URL } from "@/main";

const errorMessage = ref("");
// clear error after 5 seconds
watch(errorMessage, (newError) => {
    if (newError) {
        setTimeout(() => {
            errorMessage.value = "";
        }, 5000);
    }
});

const persons = ref<Person[]>([]);
const selectedPerson = ref<Person | null>(null);
async function fetchPersons() {
    try {
        const res = await fetch(`${SERVER_URL}/persons`);
        persons.value = await res.json();
        selectedPerson.value = persons.value[0];
    } catch (error) {
        errorMessage.value = `Error: Fetching Persons : ${error.message}`;
    }
}
onMounted(fetchPersons);

const transactions = ref<Transaction[]>([]);
async function fetchTransactions() {
    try {
        const res = await fetch(`${SERVER_URL}/transactions`);
        transactions.value = await res.json();
    } catch (error) {
        errorMessage.value = `Error: Fetching Transactions : ${error.message}`;
    }
}
onMounted(fetchTransactions);

const transactionModal = ref<HTMLDialogElement | null>(null);

function transactionAdded() {
    transactionModal.value?.close();
    fetchTransactions();
}

const owedAmount = computed(() => {
    if (!selectedPerson.value) return null;

    let borrowedAmount = 0;
    let lentAmount = 0;
    transactions.value.forEach((transaction) => {
        if (transaction.payer === selectedPerson.value.slug) {
            borrowedAmount += calculateAmountDue(transaction);
        } else {
            lentAmount += calculateAmountDue(transaction);
        }
    });
    return borrowedAmount - lentAmount;
});
</script>
