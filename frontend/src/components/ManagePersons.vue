<template>
    <div class="flex flex-col gap-4">
        <!-- Add a Person -->
        <form class="flex items-end gap-2" @submit.prevent="addPerson">
            <div class="flex-1">
                <label class="label">Name</label>
                <input v-model="name" type="text" placeholder="e.g. Alex" class="input w-full" required />
            </div>
            <button class="btn btn-primary" type="submit">Add</button>
        </form>

        <!-- Existing Persons -->
        <ul v-if="persons.length > 0" class="flex flex-col gap-2">
            <li v-for="person in persons" :key="person.slug" class="flex items-center justify-between rounded-box bg-base-200 px-3 py-2">
                <span>{{ person.name }}</span>
                <button class="btn btn-sm btn-error btn-outline" @click="removePerson(person)">Remove</button>
            </li>
        </ul>
        <p v-else class="text-sm opacity-60">No persons yet. Add one above.</p>
    </div>
</template>

<script setup lang="ts">
import { ref } from "vue";
import { SERVER_URL } from "@/main";
import type { Person } from "@/utils/person";

defineProps<{
    persons: Person[];
}>();

const emit = defineEmits(["updated"]);

const name = ref("");

async function addPerson() {
    const trimmed = name.value.trim();
    if (!trimmed) return;

    try {
        await fetch(`${SERVER_URL}/persons/create`, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ name: trimmed }),
        });
        name.value = "";
        emit("updated");
    } catch (error) {
        alert("An error occurred while adding the Person");
    }
}

async function removePerson(person: Person) {
    try {
        const res = await fetch(`${SERVER_URL}/persons/${person.slug}/delete`, {
            method: "PUT",
        });
        if (!res.ok) {
            alert((await res.text()) || "Could not remove the Person");
            return;
        }
        emit("updated");
    } catch (error) {
        alert("An error occurred while removing the Person");
    }
}
</script>
