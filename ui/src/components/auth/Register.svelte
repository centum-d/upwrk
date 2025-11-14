<script lang="ts">
    import axios from "axios";
    import DefaultLayout from "@/components/layouts/DefaultLayout.svelte";
    import * as yup from "yup";
    import {createForm} from "felte";
    import {validator} from "@felte/validator-yup";
    import {onMount} from "svelte";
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
                const response = await axios.post('/register', values);

                if (response.status === 201) {
                    await push('/login');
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

        <form class="card card-md" use:form on:submit|preventDefault autocomplete="off">
            <div class="card-body">
                <h2 class="card-title text-center mb-4">Create new account</h2>

                <div class="mb-3">
                    <label class="form-label" for="username">Username</label>
                    <input type="text" name="username" id="username" class="form-control" placeholder="Your username"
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

                <div class="form-footer">
                    <button type="submit" class="btn btn-primary w-100">Create new account</button>
                </div>
            </div>
        </form>

        <div class="text-center text-muted mt-3">
            Already have account? <a href="/login" tabindex="-1" use:link>Sign in</a>
        </div>
    </div>
</DefaultLayout>