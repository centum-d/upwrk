<script lang="ts">
    import axios from "axios";
    import {onMount} from "svelte";
    import FilterItem from "./FilterItem.svelte";
    import IconPlus from "@tabler/icons-svelte/dist/svelte/icons/IconPlus.svelte";
    import Modal from "@/components/Modal.svelte";
    import FilterForm from "@/components/filter/FilterForm.svelte";

    export let feed

    let filter = null
    let showModal = false

    let filters = []

    async function fetchFilters() {
        try {
            const response = await axios.get('/feeds/' + feed.id + '/filters')

            if (response.status === 200) {
                filters = response.data
            }
        } catch (e) {
            console.log(e.response)
        }
    }

    onMount(async () => {
        await fetchFilters()
    })

    async function handleCreate() {
        filter = null
        showModal = true
    }

    async function handleCreated(event) {
        filters = [event.detail, ...filters]
        showModal = false
    }

    async function handleDelete(event) {
        try {
            const response = await axios.delete('/feeds/' + feed.id + '/filters/' + event.detail.id);

            if (response.status === 200) {
                const index = filters.findIndex(obj => obj.id === event.detail.id);
                filters = [
                    ...filters.slice(0, index),
                    ...filters.slice(index + 1)
                ]
            }
        } catch (e) {
            console.log(e.response)
        }
    }
</script>

<div class="card">
    <div class="card-header">
        <h3 class="card-title">Filters</h3>

        <div class="card-actions">
            <a href={"#"} on:click|preventDefault={() => showModal = true} class="btn btn-icon btn-primary">
                <IconPlus stroke="1.5" size="20"/>
            </a>
        </div>
    </div>

    {#if filters.length}
        <div class="list-group list-group-flush list-group-hoverable">
            {#each filters as filter (filter.id)}
                <FilterItem {feed} {filter} on:filterDelete={handleDelete}/>
            {/each}
        </div>
    {:else }
        <div class="card-body">
            No filters
        </div>
    {/if}
</div>

<Modal bind:showModal>
    <span slot="header">
        New Filter
    </span>

    <FilterForm {feed} on:filterCreated={handleCreated}/>
</Modal>