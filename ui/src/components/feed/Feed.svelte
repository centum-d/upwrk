<script lang="ts">
    import {onMount} from "svelte";
    import axios from "axios";
    import JobList from "@/components/job/JobList.svelte";
    import Breadcrumbs from "@/components/Breadcrumbs.svelte";
    import FilterList from "@/components/filter/FilterList.svelte";
    import DashLayout from "@/components/layouts/DashLayout.svelte";

    export let params = {}

    let feed = null

    let breadcrumbs = [
        {
            'name': 'Feeds',
            'url': '/'
        },
    ]

    onMount(async () => {
        try {
            const response = await axios.get('/feeds/' + params.fdid)

            if (response.status === 200) {
                feed = response.data

                breadcrumbs.push({
                    'name': feed.name,
                    'url': ''
                })
            }
        } catch (e) {
            console.log(e.response)
        }
    })
</script>

<DashLayout>
    {#if feed}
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
                                {feed.name}
                            </h2>
                        </div>
                    </div>
                </div>
            </div>

            <div class="page-body">
                <div class="container-xl mb-3">
                    <FilterList {feed}/>
                </div>

                <div class="container-xl">
                    <JobList {feed}/>
                </div>
            </div>
        </div>
    {/if}
</DashLayout>
