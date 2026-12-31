import { createApp } from "vue";
import App from "./App.vue";
import Home from "./views/Home.vue";
import "./assets/global.css";
import "./assets/app.css";
import {createRouter, createWebHistory} from "vue-router";

const router = createRouter({
    history: createWebHistory(),
    routes: [
        {path: '/', name: 'Home', component: Home},
        {path: '/movies', name: 'Movies', component: () => import('./views/Movies.vue')},
        {path: '/tv', name: "TV", component: () => import('./views/TV.vue')},
        {path: '/books', name: "Books", component: () => import('./views/Books.vue')},
        {path: '/:pathMatch(.*)*', redirect: '/'},
    ]
})
createApp(App)
.use(router)
.mount("#app");
