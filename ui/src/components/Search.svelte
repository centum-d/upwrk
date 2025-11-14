<script lang="ts">
    import IconSearch from "@tabler/icons-svelte/dist/svelte/icons/IconSearch.svelte";

    export let searchTerm;
</script>

<div class="input-icon">
    <input type="text" id="search-field" class="form-control" placeholder="Search…" bind:value={searchTerm} on:input>
    <span class="input-icon-addon">
        <IconSearch stroke="1.5" size="20" />
    </span>
</div>