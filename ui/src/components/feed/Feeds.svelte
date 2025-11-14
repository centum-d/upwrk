<script lang="ts">
    import FeedForm from "@/components/feed/FeedForm.svelte";
    import {onMount} from "svelte";
    import axios from "axios";
    import FeedItem from "@/components/feed/FeedItem.svelte";
    import IconPlus from "@tabler/icons-svelte/dist/svelte/icons/IconPlus.svelte";

    let feed = null
    let feeds = []

    onMount(async () => {
        const response = await axios.get('/feeds')

        if (response.status === 200) {
            feeds = response.data
        }
    })

    async function handleCreate() {
        feed = null
        let modal = bootstrap.Modal.getOrCreateInstance(document.getElementById('modal-create-feed'))
        modal.show();
    }

    async function handleCreated(event) {
        feeds = [event.detail, ...feeds]

        let modal = bootstrap.Modal.getInstance(document.getElementById('modal-create-feed'))
        modal.hide();
    }

    async function handleDelete(event) {
        try {
            const response = await axios.delete('/feeds/' + event.detail.id);

            if (response.status === 200) {
                const index = feeds.findIndex(obj => obj.id === event.detail.id);
                feeds = [
                    ...feeds.slice(0, index),
                    ...feeds.slice(index + 1)
                ]
            }
        } catch (e) {
            console.log(e.response)
        }
    }
</script>

<div class="page-wrapper">
    <div class="page-header d-print-none">
        <div class="container-xl">
            <div class="row g-2 align-items-center">
                <div class="col">
                    <!-- Page pre-title -->
                    <div class="page-pretitle">
                        Overview
                    </div>
                    <h2 class="page-title">
                        Feeds
                    </h2>
                </div>

                {#if feeds && feeds.length > 0}
                    <!-- Page title actions -->
                    <div class="col-auto ms-auto d-print-none">
                        <div class="btn-list">
                            <a href="/#/" on:click|preventDefault={handleCreate}
                               class="btn btn-primary d-none d-sm-inline-block">
                                <IconPlus class="me-2" stroke="1.5" size="20"/>
                                Create new feed
                            </a>

                            <a href="/#/" on:click|preventDefault={handleCreate} class="btn btn-primary d-sm-none btn-icon">
                                <IconPlus stroke="1.5" size="20"/>
                            </a>
                        </div>
                    </div>
                {/if}
            </div>
        </div>
    </div>

    {#if feeds && feeds.length > 0}
        <div class="page-body">
            <div class="container-xl">
                <div class="col-12">
                    <div class="card">
                        <div class="list-group list-group-flush list-group-hoverable">
                            {#each feeds as feed (feed.id)}
                                <FeedItem {feed} on:feedDelete={handleDelete}/>
                            {/each}
                        </div>
                    </div>
                </div>
            </div>
        </div>
    {:else}
        <div class="container-xl d-flex flex-column justify-content-center">
            <div class="empty">
                <div class="empty-img"><img src="./static/illustrations/undraw_printing_invoices_5r4r.svg" height="128" alt="">
                </div>
                <p class="empty-title">No feeds found</p>
                <p class="empty-subtitle text-muted">
                    Add your first upwork feed to this awesome app
                </p>
                <div class="empty-action">
                    <a href="/#/" on:click|preventDefault={handleCreate} class="btn btn-primary">
                        <IconPlus class="me-2" stroke="1.5" size="20"/>
                        Add your first feed
                    </a>
                </div>
            </div>
        </div>
    {/if}
</div>

<div class="modal modal-blur" id="modal-create-feed" tabindex="-1" style="display: none;" aria-hidden="true">
    <div class="modal-dialog modal-dialog-centered" role="document">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title">New Feed</h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>

            <div class="modal-body">
                <FeedForm {feed} on:feedCreated={handleCreated}/>
            </div>
        </div>
    </div>
</div>