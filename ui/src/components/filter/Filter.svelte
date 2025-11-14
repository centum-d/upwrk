<script lang="ts">
    import {onMount} from "svelte";
    import axios from "axios";
    import Breadcrumbs from "@/components/Breadcrumbs.svelte";
    import JobItem from "@/components/job/JobItem.svelte";
    import IconPencil from "@tabler/icons-svelte/dist/svelte/icons/IconPencil.svelte";
    import IconCopy from "@tabler/icons-svelte/dist/svelte/icons/IconCopy.svelte";
    import IconSum from "@tabler/icons-svelte/dist/svelte/icons/IconSum.svelte";
    import IconEye from "@tabler/icons-svelte/dist/svelte/icons/IconEye.svelte";
    import IconEyeOff from "@tabler/icons-svelte/dist/svelte/icons/IconEyeOff.svelte";
    import FilterForm from "@/components/filter/FilterForm.svelte";
    import {notifications} from '@/stores/notifications'
    import copy from 'copy-to-clipboard';
    import DashLayout from "@/components/layouts/DashLayout.svelte";

    export let params = {}
    // export let fdid, frid;

    let feed = null
    let url = null
    let read = 0
    let unread = 0

    let breadcrumbs = [
        {
            'name': 'Feeds',
            'url': '/'
        },
    ]

    async function handleFilterUpdated(event) {
        filter = event.detail

        await fetchJobs()
    }

    async function handleJobUpdated(event) {
        let job = event.detail

        let index = jobs.findIndex(j => j.id === job.id)

        if (index !== -1) {
            jobs[index] = job
        }
    }

    async function fetchFeed() {
        try {
            const response = await axios.get('/feeds/' + params.fdid)

            if (response.status === 200) {
                feed = response.data

                breadcrumbs.push({
                    'name': feed.name,
                    'url': '/feeds/' + feed.id
                })
            }
        } catch (e) {
            console.log(e.response)
        }
    }

    async function fetchJobs() {
        try {
            const response = await axios.get('/feeds/' + params.fdid + '/filters/' + params.frid + '/jobs')

            if (response.status === 200) {
                jobs = response.data
            }
        } catch (e) {
            console.log(e.response)
        }
    }

    async function fetchFilter() {
        try {
            const response = await axios.get('/feeds/' + params.fdid + '/filters/' + params.frid)

            if (response.status === 200) {
                filter = response.data

                breadcrumbs.push({
                    'name': filter.name,
                    'url': ''
                })
            }
        } catch (e) {
            console.log(e.response)
        }
    }

    onMount(async () => {
        await fetchFeed()
        await fetchFilter()
        await fetchJobs()
    })

    setInterval(async () => {
        await fetchJobs()
    }, 30000)

    const copyToClipboard = async (text) => {
        copy(text)

        notifications.success('Has been copied to clipboard')
    }

    $: jobs = []
    $: filter = null

    $: if (filter) {
        url = import.meta.env.VITE_API_URL + "/rss/" + filter.id
    }

    $: if (jobs) {
        read = jobs.filter(job => job.read == 1).length
    }

    $: if (jobs) {
        unread = jobs.filter(job => job.read == 0).length
    }
</script>


<DashLayout>
    {#if filter}
        <div class="page-wrapper">
            <div class="page-header d-print-none">
                <Breadcrumbs items="{breadcrumbs}"/>

                <div class="container-xl">
                    <div class="row g-2 align-items-center">
                        <div class="col">
                            <!-- Page pre-title -->
                            <div class="page-pretitle">
                                Overview
                            </div>
                            <h2 class="page-title">
                                {filter.name}
                            </h2>
                        </div>
                    </div>
                </div>
            </div>

            <div class="page-body">
                <div class="container-xl">
                    <div class="card mb-2">
                        <div class="card-body">
                            <h4 class="mb-1">RSS link</h4>
                            {url} <a href={""} on:click|preventDefault={copyToClipboard(url)}>
                            <IconCopy stroke="1.5" size="20"/>
                        </a>
                        </div>
                    </div>

                    <div class="row">
                        <div class="col-12 col-lg-4">
                            <div class="sticky-top">
                                <div class="pt-1">
                                    <div class="card d-none d-lg-block">
                                        <div class="card-body">
                                            <FilterForm {feed} {filter} on:filterUpdated={handleFilterUpdated}/>
                                        </div>
                                    </div>

                                    <a data-bs-toggle="offcanvas" href="#offcanvasStart" role="button"
                                       aria-controls="offcanvasStart" class="btn btn-primary d-block d-lg-none mb-2">
                                        <IconPencil stroke="1.5" size="20" class="me-2"/>
                                        Update filter
                                    </a>
                                </div>
                            </div>
                        </div>

                        <div class="col-12 col-lg-8">
                            <div class="pt-1">
                                {#if jobs && jobs.length}
                                    <div class="row row-cards mb-3">
                                        <div class="col-6 col-sm-4 col-lg-4">
                                            <div class="card card-sm">
                                                <div class="card-body">
                                                    <div class="row align-items-center">
                                                        <div class="col-auto">
                                                            <div class="bg-primary text-white avatar shadow-none rounded-circle">
                                                                <IconSum stroke="1.5" size="16"/>
                                                            </div>
                                                        </div>
                                                        <div class="col">
                                                            <div class="font-weight-medium">
                                                                {jobs.length} jobs
                                                            </div>
                                                            <div class="text-muted">
                                                                Total
                                                            </div>
                                                        </div>
                                                    </div>
                                                </div>
                                            </div>
                                        </div>

                                        <div class="col-6 col-sm-4 col-lg-4">
                                            <div class="card card-sm">
                                                <div class="card-body">
                                                    <div class="row align-items-center">
                                                        <div class="col-auto">
                                                            <div class="bg-green text-white avatar shadow-none rounded-circle">
                                                                <IconEyeOff stroke="1.5" size="16"/>
                                                            </div>
                                                        </div>
                                                        <div class="col">
                                                            <div class="font-weight-medium">
                                                                {unread} jobs
                                                            </div>
                                                            <div class="text-muted">
                                                                Unread
                                                            </div>
                                                        </div>
                                                    </div>
                                                </div>
                                            </div>
                                        </div>

                                        <div class="col-12 col-sm-4 col-lg-4">
                                            <div class="card card-sm">
                                                <div class="card-body">
                                                    <div class="row align-items-center">
                                                        <div class="col-auto">
                                                            <div class="bg-info text-white avatar shadow-none rounded-circle">
                                                                <IconEye stroke="1.5" size="16"/>
                                                            </div>
                                                        </div>
                                                        <div class="col">
                                                            <div class="font-weight-medium">
                                                                {read} jobs
                                                            </div>
                                                            <div class="text-muted">
                                                                Read
                                                            </div>
                                                        </div>
                                                    </div>
                                                </div>
                                            </div>
                                        </div>
                                    </div>
                                {/if}

                                <div class="card">
                                    {#if jobs && jobs.length}
                                        <div class="list-group list-group-flush list-group-hoverable">
                                            {#each jobs as job (job.id)}
                                                <JobItem {feed} {job} on:jobUpdated={handleJobUpdated}/>
                                            {/each}
                                        </div>
                                    {:else }
                                        <div class="card-body">
                                            No jobs
                                        </div>
                                    {/if}
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </div>

        <div class="modal modal-blur" id="modal-update-filter" tabindex="-1" style="display: none;" aria-hidden="true">
            <div class="modal-dialog modal-dialog-centered" role="document">
                <div class="modal-content">
                    <div class="modal-header">
                        <h5 class="modal-title">Update Filter</h5>
                        <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
                    </div>

                    <div class="modal-body">
                        <FilterForm {feed} {filter} on:filterUpdated={handleFilterUpdated}/>
                    </div>
                </div>
            </div>
        </div>

        <div class="offcanvas offcanvas-start" tabindex="-1" id="offcanvasStart" aria-labelledby="offcanvasStartLabel">
            <div class="offcanvas-header">
                <h2 class="offcanvas-title" id="offcanvasStartLabel">Update Filter</h2>
                <button type="button" class="btn-close text-reset" data-bs-dismiss="offcanvas"
                        aria-label="Close"></button>
            </div>
            <div class="offcanvas-body">
                <FilterForm {feed} {filter} on:filterUpdated={handleFilterUpdated}/>
            </div>
        </div>
    {/if}
</DashLayout>
