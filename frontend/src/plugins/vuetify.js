import 'vuetify/styles'
import '@mdi/font/css/materialdesignicons.css'
import { createVuetify } from 'vuetify'

// コンポーネントを個別にインポート
import { VApp } from 'vuetify/components/VApp'
import { VMain } from 'vuetify/components/VMain'
import { VContainer, VRow, VCol, VSpacer } from 'vuetify/components/VGrid'
import { VAppBar, VAppBarTitle } from 'vuetify/components/VAppBar'
import { VCard, VCardTitle, VCardText, VCardActions } from 'vuetify/components/VCard'
import { VBtn } from 'vuetify/components/VBtn'
import { VChip } from 'vuetify/components/VChip'
import { VIcon } from 'vuetify/components/VIcon'
import { VTextField } from 'vuetify/components/VTextField'
import { VTextarea } from 'vuetify/components/VTextarea'
import { VSelect } from 'vuetify/components/VSelect'
import { VMenu } from 'vuetify/components/VMenu'
import { VTabs, VTab } from 'vuetify/components/VTabs'
import { VWindow, VWindowItem } from 'vuetify/components/VWindow'
import { VSnackbar } from 'vuetify/components/VSnackbar'
import { VList, VListItem, VListItemTitle, VListItemSubtitle } from 'vuetify/components/VList'
import { VCheckbox } from 'vuetify/components/VCheckbox'
import { VExpansionPanels, VExpansionPanel, VExpansionPanelTitle, VExpansionPanelText } from 'vuetify/components/VExpansionPanel'
import { VProgressCircular } from 'vuetify/components/VProgressCircular'
import { VDivider } from 'vuetify/components/VDivider'
import { VBanner } from 'vuetify/components/VBanner'
import { VDialog } from 'vuetify/components/VDialog'
import { VFileInput } from 'vuetify/components/VFileInput'
import { VAlert } from 'vuetify/components/VAlert'

const vuetify = createVuetify({
components: {
    VApp,
    VMain,
    VContainer,
    VRow,
    VCol,
    VSpacer,
    VAppBar,
    VAppBarTitle,
    VCard,
    VCardTitle,
    VCardText,
    VCardActions,
    VBtn,
    VChip,
    VIcon,
    VTextField,
    VTextarea,
    VSelect,
    VMenu,
    VTabs,
    VTab,
    VWindow,
    VWindowItem,
    VSnackbar,
    VList,
    VListItem,
    VListItemTitle,
    VListItemSubtitle,
    VCheckbox,
    VExpansionPanels,
    VExpansionPanel,
    VExpansionPanelTitle,
    VExpansionPanelText,
    VProgressCircular,
    VDivider,
    VBanner,
    VDialog,
    VFileInput,
    VAlert,
},
theme: {
    defaultTheme: 'dark',
    themes: {
    dark: {
        colors: {
        primary: '#1976D2',
        secondary: '#424242',
        accent: '#82B1FF',
        error: '#FF5252',
        info: '#2196F3',
        success: '#4CAF50',
        warning: '#FB8C00',
        },
    },
    },
},
})

export default vuetify