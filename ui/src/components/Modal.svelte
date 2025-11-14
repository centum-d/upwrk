<script lang="ts">
    export let showModal;
    export let size = 'md';
</script>

{#if showModal}
    <div on:close={() => (showModal = false)} class="modal modal-{size} modal-blur fade show position-fixed" class:open="{showModal}">
        <div class="modal-dialog modal-dialog-centered" role="document">
            <div class="modal-content">
                <div class="modal-header">
                    <h5 class="modal-title">
                        <slot name="header"/>
                    </h5>

                    <button type="button" class="btn-close" on:click={() => (showModal = false)}></button>
                </div>

                <div class="modal-body">
                    <slot/>
                </div>
            </div>
        </div>
    </div>

    <div class="modal-backdrop fade show"></div>
{/if}

<style>
    .open {
        display: block;
    }
</style>