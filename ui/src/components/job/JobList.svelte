<script lang="ts">
    import axios from "axios";
    import {onMount} from "svelte";
    import JobItem from "./JobItem.svelte";

    export let feed

    let jobs = []

    async function fetchJobs() {
        try {
            const response = await axios.get('/feeds/' + feed.id + '/jobs')

            if (response.status === 200) {
                jobs = response.data
            }
        } catch (e) {
            console.log(e.response)
        }
    }

    onMount(async () => {
        await fetchJobs()
    })

    setInterval(async () => {
        await fetchJobs()
    }, 30000)
</script>

<div class="card">
    <div class="card-header justify-content-between">
        <h3 class="card-title">Jobs</h3>
    </div>

    {#if jobs.length}
        <div class="list-group list-group-flush list-group-hoverable">
            {#each jobs as job (job.id)}
                <JobItem {feed} {job}/>
            {/each}
        </div>
    {:else }
        <div class="card-body">
            No jobs
        </div>
    {/if}
</div>