<script lang="ts">
    import {createEventDispatcher} from "svelte";
    import FilterForm from "./FilterForm.svelte";
    import IconEye from "@tabler/icons-svelte/dist/svelte/icons/IconEye.svelte";
    import IconPencil from "@tabler/icons-svelte/dist/svelte/icons/IconPencil.svelte";
    import IconTrash from "@tabler/icons-svelte/dist/svelte/icons/IconTrash.svelte";
    import {link} from "svelte-spa-router";

    const dispatch = createEventDispatcher();

    export let feed, filter

    let url = '/feeds/' + feed.id + '/filters/' + filter.id

    let showDelete = false

    async function handleUpdated(event) {
        filter = event.detail
        let modal = bootstrap.Modal.getInstance(document.getElementById('modal-filter-' + filter.id))
        modal.hide()
    }

    $: if (showDelete) {
        setTimeout(() => {
            showDelete = false
        }, 3000)
    }
</script>

<div class="list-group-item">
    <div class="row align-items-center">
        <div class="col-auto"><span class="badge bg-green"></span></div>
        <div class="col-auto">
            <a href="{url}" use:link>
                <span class="avatar">{filter.name.substring(2,0)}</span>
            </a>
        </div>
        <div class="col text-truncate">
            <a href="{url}" use:link class="text-reset d-block">{filter.name}</a>
            <strong>All of these words:</strong> {filter.and_terms}
            <strong>Any of these words:</strong> {filter.or_terms}
            <strong>Exclude these words:</strong> {filter.exclude_terms}
        </div>
        <div class="col-auto d-flex align-items-center">
            {#if showDelete}
                <a href="/#/" class="text-red me-1" on:click|preventDefault={dispatch('filterDelete', filter)}>
                    Press to remove
                </a>
            {:else}
                <a href="{url}" use:link class="me-1">
                    <IconEye stroke="1.5" size="20"/>
                </a>
                <a href="/#/" class="me-1" data-bs-toggle="modal" data-bs-target="#modal-filter-{filter.id}">
                    <IconPencil stroke="1.5" size="20"/>
                </a>
            {/if}

            <a href="/#/" on:click|preventDefault={() => {showDelete = !showDelete}}>
                <IconTrash stroke="1.5" size="20"/>
            </a>
        </div>
    </div>
</div>

<div class="modal modal-blur" id="modal-filter-{filter.id}" tabindex="-1" style="display: none;" aria-hidden="true">
    <div class="modal-dialog modal-dialog-centered" role="document">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title">Update Filter</h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>

            <div class="modal-body">
                <FilterForm {feed} {filter} on:filterUpdated={handleUpdated}/>
            </div>
        </div>
    </div>
</div>