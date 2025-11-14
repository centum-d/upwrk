<script lang="ts">
    import { flip } from "svelte/animate";
    import { fly } from "svelte/transition";
    import {notifications} from "@/stores/notifications";
    // import {IconAlertCircle, IconAlertTriangle, IconCheck, IconInfoCircle} from "@tabler/icons-svelte";

    // let icons = {
    //     danger: IconAlertCircle,
    //     success: IconCheck,
    //     warning: IconAlertTriangle,
    //     info: IconInfoCircle,
    // };
</script>

<div class="notifications">
    {#each $notifications as notification (notification.id)}
        <div class="alert alert-{notification.type} alert-dismissible" class:alert-important={notification.important} role="alert" animate:flip transition:fly={{ y: 30 }}>
            <div class="d-flex">
<!--                <div>-->
<!--                    <svelte:component this={icons[notification.type]} class="icon alert-icon"/>-->
<!--                </div>-->
                <div>{notification.message}</div>
            </div>
        </div>
    {/each}
</div>

<style>
    .notifications {
        position: fixed;
        top: 2%;
        right: 2%;
        margin: 0 auto;
        padding: 0;
        z-index: 9999;
        display: flex;
        flex-direction: column;
        justify-content: flex-start;
        align-items: center;
        pointer-events: none;
    }
</style>