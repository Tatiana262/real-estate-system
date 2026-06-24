import { AdminPage } from './pages/Admin/AdminPage';
import { AuthPage } from './pages/Auth/AuthPage';
import { FavoritesPage } from './pages/Favorites/FavoritesPage';
import {HomePage} from './pages/Home/HomePage';
import { ListingDetailsPage } from './pages/Listing/ListingDetailsPage';
import { SearchPage } from './pages/Search/SearchPage';
// import Auth from './pages/Auth';


import { HOME_ROUTE, ADMIN_ROUTE, LOGIN_ROUTE, REGISTRATION_ROUTE, SEARCH_ROUTE, DETAILS_ROUTE, FAVORITES_ROUTE } from './utils/consts';


interface IRoute {
    path: string;
    Component: React.ComponentType; // Это тип любого React-компонента (функционального или классового)
}

export const authRoutes: IRoute[] = [
    {
        path: ADMIN_ROUTE,
        Component: AdminPage,
    },
    {
        path: FAVORITES_ROUTE,
        Component: FavoritesPage,
    }
];


export const publicRoutes: IRoute[] = [
    {
        path: LOGIN_ROUTE,
        Component: AuthPage
    },

    {
        path: REGISTRATION_ROUTE,
        Component: AuthPage
    },

    {
        path: HOME_ROUTE,
        Component: HomePage,
    },

    {
        path: SEARCH_ROUTE,
        Component: SearchPage,
    },

    {
        path: DETAILS_ROUTE,
        Component: ListingDetailsPage,
    }, 

   
   
]