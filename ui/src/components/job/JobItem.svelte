<script lang="ts">
    import IconHeart from "@tabler/icons-svelte/dist/svelte/icons/IconHeart.svelte";
    import IconChevronLeft from "@tabler/icons-svelte/dist/svelte/icons/IconChevronLeft.svelte";

    import {createEventDispatcher} from "svelte";
    import axios from "axios";

    const dispatch = createEventDispatcher();

    export let feed, job

    const humanDateFormat = convert(Math.floor(Date.now() / 1000) - job.published)

    async function setIsRead() {
        const response = await axios.put('/feeds/' + feed.id + '/jobs/' + job.id, {
            read: "true"
        });

        if (response.status === 200) {
            job = response.data

            dispatch('jobUpdated', response.data)
        }
    }

    async function handleStart() {
        const response = await axios.put('/feeds/' + feed.id + '/jobs/' + job.id, {
            start: job.start ? "false" : "true"
        });

        if (response.status === 200) {
            job = response.data

            dispatch('jobUpdated', response.data)
        }
    }

    async function handleShowInfo() {
        let modal = bootstrap.Modal.getOrCreateInstance(document.getElementById(`modal-job-${job.id}`))
        modal.show();

        await setIsRead()
    }

    function convert(x) {
        let h = ~~(x / 3600), m = ~~((x - h * 3600) / 60),
            s = x - h * 3600 - m * 60;
        let words = ['hour', 'minute', 'second'];
        return [h, m, s].map((x, i) => !x ? '' :
            `${x} ${words[i]}${x !== 1 ? 's' : ''}`)
            .filter(x => x).join(', ').replace(/,([^,]*)$/, ' and$1')
    }

    $: description = job.description.replace('<a href="' + job.link + '">click to apply</a>', '');
</script>


<div class="list-group-item" class:bg-warning-lt={job.start}>
    <div class="row align-items-center">
        <div class="col-auto"><span class="badge" class:bg-green={!job.read} class:bg-gray-900={job.read}></span></div>
<!--        <div class="col-auto">-->
<!--            <button class="btn btn-icon border-0 shadow-none rounded-circle text-danger">-->
<!--                <IconHeart stroke="1.5" size="20"/>-->
<!--            </button>-->
<!--        </div>-->

        <div class="col-auto">
            <a href={"#"} on:click|preventDefault={handleShowInfo}>
                <span class="avatar">{feed.name.substring(2,0)}</span>
            </a>
        </div>
        <div class="col">
            <a href={"#"} on:click|preventDefault={handleShowInfo} class="text-decoration-none text-dark-emphasis" class:opacity-50={job.read}>
                <h4 class="d-block mb-0">{job.title}</h4>
                <div class="d-block text-muted text-truncate mt-n1">{humanDateFormat}</div>
            </a>
        </div>
        <div class="col-auto">
            <button class="start d-none btn btn-icon rounded-circle" on:click|preventDefault={handleStart}>
                <IconChevronLeft stroke="1.5" size="20"/>
            </button>
        </div>
    </div>
</div>

<div class="modal modal-blur" id="modal-job-{job.id}" tabindex="-1" style="display: none;" aria-hidden="true">
    <div class="modal-dialog modal-xl modal-dialog-centered" role="document">
        <div class="modal-content">
            <div class="modal-header">
                <h5 class="modal-title">{job.title}</h5>
                <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Close"></button>
            </div>

            <div class="modal-body">
                {@html description}
            </div>

            <div class="modal-footer">
<!--                <button class="btn btn-icon border-0 shadow-none rounded-circle text-danger">-->
<!--                    <IconHeart stroke="1.5" size="20"/>-->
<!--                </button>-->

                <button type="button" class="btn btn-outline-danger" data-bs-dismiss="modal" aria-label="Close">
                    Close
                </button>

                <a href="{job.link}" target="_blank" class="btn btn-primary">
                    Open job
                </a>
            </div>
        </div>
    </div>
</div>

<style lang="scss">
  .list-group-item {
    &:hover {
      .start {
        display: block !important;
      }
    }
  }
</style>