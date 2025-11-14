<script lang="ts">
    import axios from "axios";
    import DefaultLayout from "@/components/layouts/DefaultLayout.svelte";
    import * as yup from "yup";
    import {createForm} from "felte";
    import {validator} from "@felte/validator-yup";
    import {onMount} from "svelte";
    import {auth} from "@/stores/auth";
    import {link, push} from "svelte-spa-router";

    let initialValues = {
        username: '',
        password: '',
    }

    const schema = yup.object({
        username: yup.string().required(),
        password: yup.string().required(),
    });

    const {form, data, reset, errors, setFields} = createForm({
        extend: validator({schema}),
        onSubmit: async (values) => {
            try {
                const response = await axios.post('/login', values);

                if (response.status === 200) {
                    auth.set(response.data)

                    await push('/');
                }
            } catch (e) {
                console.log(e.response)
            }
        },
    });

    onMount(async () => {
        setFields(initialValues)
    })
</script>

<DefaultLayout>
    <div class="container container-tight py-4">
        <div class="text-center mb-4">
            <img src="./static/logo.svg" height="36" alt="">
        </div>
        <div class="card card-md">
            <div class="card-body">
                <h2 class="h2 text-center mb-4">Login to your account</h2>

                <form use:form on:submit|preventDefault autocomplete="off">
                    <div class="mb-3">
                        <label class="form-label" for="username">Username</label>
                        <input type="text" name="username" id="username" class="form-control"
                               placeholder="Your username"
                               autocomplete="off" class:is-invalid={$errors.username}>
                        {#if $errors.username}
                            <span class="invalid-feedback">{$errors.username}</span>
                        {/if}
                    </div>

                    <div class="mb-3">
                        <label class="form-label" for="password">Password</label>
                        <input type="password" name="password" id="password" class="form-control"
                               placeholder="Your password"
                               autocomplete="off" class:is-invalid={$errors.password}>
                        {#if $errors.password}
                            <span class="invalid-feedback">{$errors.password}</span>
                        {/if}
                    </div>

                    <div class="mb-2">
                        <label class="form-check">
                            <input type="checkbox" class="form-check-input"/>
                            <span class="form-check-label">Remember me on this device</span>
                        </label>
                    </div>

                    <div class="form-footer">
                        <button type="submit" class="btn btn-primary w-100">Sign in</button>
                    </div>
                </form>
            </div>
        </div>
        <div class="text-center text-muted mt-3">
            Don't have account yet? <a href="/registration" use:link>Sign up</a>
        </div>
    </div>
</DefaultLayout>