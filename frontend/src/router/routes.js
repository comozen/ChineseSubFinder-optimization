import RouterPlaceholder from 'components/RouterPlaceholder';

const routes = [
  {
    path: '/',
    component: () => import('layouts/MainLayout.vue'),
    redirect: { name: 'library.movie.list' },
    children: [
      {
        name: 'library.movie.list',
        path: 'movies',
        component: () => import('pages/library/movies/index.vue'),
        meta: { title: '电影', icon: 'movie' },
      },
      {
        name: 'library.tv.list',
        path: 'tvs',
        component: () => import('pages/library/tvs/index.vue'),
        meta: { title: '剧集', icon: 'live_tv' },
      },
      {
        name: 'tasks',
        path: 'tasks',
        component: () => import('pages/tasks/index.vue'),
        meta: { title: '任务', icon: 'task_alt' },
      },
      {
        name: 'settings',
        path: 'settings',
        component: () => import('pages/settings/index.vue'),
        meta: { title: '配置中心', icon: 'settings' },
      },
    ],
  },

  {
    path: '/access',
    component: RouterPlaceholder,
    children: [
      {
        path: 'login',
        component: () => import('pages/access/login/index.vue'),
      },
    ],
  },

  {
    path: '/setup',
    component: () => import('pages/setup/index.vue'),
  },
  // Always leave this as last one,
  // but you can also remove it
  {
    path: '/:catchAll(.*)*',
    component: () => import('pages/Error404.vue'),
  },
];

export default routes;
