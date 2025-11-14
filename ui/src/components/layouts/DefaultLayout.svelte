<script lang="ts">
    import {onMount} from "svelte";
    import pjson from '@/../package.json';

    onMount(() => {
        document.body.classList.remove('layout-boxed');
        document.body.classList.add('d-flex', 'flex-column');
        document.getElementById('app').classList.add('page-center');
    })
</script>

<slot/>

<div class="position-absolute end-0 top-0 mt-2 me-2">
    {pjson.version}
</div>