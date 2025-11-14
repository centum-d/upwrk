<script lang="ts">
    import {link} from "svelte-spa-router";
    import {createEventDispatcher} from "svelte";
    import FeedForm from "./FeedForm.svelte";
    import IconEye from "@tabler/icons-svelte/dist/svelte/icons/IconEye.svelte";
    import IconPencil from "@tabler/icons-svelte/dist/svelte/icons/IconPencil.svelte";
    import IconTrash from "@tabler/icons-svelte/dist/svelte/icons/IconTrash.svelte";

    const dispatch = createEventDispatcher();

    export let feed

    let url = '/feeds/' + feed.id

    let showDelete = false

    async function handleUpdated(event) {
        feed = event.detail

        let modal = bootstrap.Modal.getInstance(document.getElementById('modal-feed-' + feed.id))
        modal.hide();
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
                <span class="avatar">{feed.name.substring(2,0)}</span>
            </a>
        </div>
        <div class="col text-truncate">
            <a href="{url}" class="text-reset d-block" use:link>{feed.name}</a>
            {#if feed.path.length }
                <div class="d-block text-muted text-truncate mt-n1">{feed.path}</div>
            {/if}
        </div>
        <div class="col-auto d-flex align-items-center">
            {#if showDelete}
                <a href="/#/" class="text-red me-1" on:click|preventDefault={dispatch('feedDelete', feed)}>
                    Press to remove
                </a>
            {:else}
                <a href="{url}" class="me-1" use:link>
                    <IconEye stroke="1.5" size="20"/>
                </a>
                <a href="/#/" class="me-1" data-bs-toggle="modal" data-bs-target="#modal-feed-{feed.id}">
                    <IconPencil stroke="1.5" size="20"/>
                </a>
            {/if}

            <a href="/#/" on:click|preventDefault={() => {showDelete = !showDelete}}>
                <IconTrash stroke="1.5" size="20"/>
            </a>
        </div>
    </div>
</div>

<div class="modal modal-blur" id="modal-feed-{feed.id}" tabindex="-1" style="display: none;" aria-hidden="true">
    <div class="modal-dialog modal-dialog-centered" role="document">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title">Update Feed</h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>

            <div class="modal-body">
                <FeedForm {feed} on:feedUpdated={handleUpdated}/>
            </div>
        </div>
    </div>
</div>