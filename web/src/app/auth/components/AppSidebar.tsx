import { Link, useMatchRoute } from '@tanstack/react-router'
import { BotIcon, HomeIcon, KanbanSquareIcon, KeyRoundIcon, MessageSquareIcon, PlugIcon, ServerIcon, SparklesIcon, UsersIcon, WorkflowIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { GENAGENTS_PERMISSIONS } from '@/app/genagents/domain/permissions'
import { GENMONITOR_PERMISSIONS } from '@/app/genmonitor/domain/permissions'
import { GENTASKS_PERMISSIONS } from '@/app/gentasks/domain/permissions'
import { useCapabilities } from '@/shared/components/CapabilitiesContext'
import { isModuleEnabled, MODULE_IDS } from '@/shared/domain/capabilities'
import { useInstanceName } from '@/shared/hooks/useInstanceName'
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  useSidebar,
} from '@/shared/ui/sidebar'
import { PERMISSIONS } from '../domain/session'
import { useAuth } from './AuthContext'
import { UserMenu } from './UserMenu'

export function AppSidebar() {
  const { t } = useTranslation()
  const { can } = useAuth()
  const { enabledModules } = useCapabilities()
  const { setOpenMobile } = useSidebar()
  const matchRoute = useMatchRoute()
  const instanceName = useInstanceName() ?? t('app.name')

  const navigationEntries = [
    { to: '/', label: t('app.nav.home'), icon: HomeIcon, visible: true, matchesNested: false },
    {
      to: '/tasks',
      label: t('app.nav.tasks'),
      icon: KanbanSquareIcon,
      visible: isModuleEnabled(enabledModules, MODULE_IDS.gentasks) && can(GENTASKS_PERMISSIONS.boardRead),
      matchesNested: true,
    },
    {
      to: '/host',
      label: t('app.nav.host'),
      icon: ServerIcon,
      visible: isModuleEnabled(enabledModules, MODULE_IDS.genmonitor) && can(GENMONITOR_PERMISSIONS.hostRead),
      matchesNested: false,
    },
    {
      to: '/ai/accounts',
      label: t('app.nav.aiAccounts'),
      icon: KeyRoundIcon,
      visible: isModuleEnabled(enabledModules, MODULE_IDS.genagents) && can(GENAGENTS_PERMISSIONS.accountManage),
      matchesNested: false,
    },
    {
      to: '/ai/bots',
      label: t('app.nav.aiBots'),
      icon: BotIcon,
      visible: isModuleEnabled(enabledModules, MODULE_IDS.genagents) && can(GENAGENTS_PERMISSIONS.botRead),
      matchesNested: false,
    },
    {
      to: '/ai/skills',
      label: t('app.nav.aiSkills'),
      icon: SparklesIcon,
      visible: isModuleEnabled(enabledModules, MODULE_IDS.genagents) && can(GENAGENTS_PERMISSIONS.skillManage),
      matchesNested: false,
    },
    {
      to: '/ai/mcp-servers',
      label: t('app.nav.aiMcpServers'),
      icon: PlugIcon,
      visible: isModuleEnabled(enabledModules, MODULE_IDS.genagents) && can(GENAGENTS_PERMISSIONS.mcpServerManage),
      matchesNested: false,
    },
    {
      to: '/ai/runners',
      label: t('app.nav.aiRunners'),
      icon: WorkflowIcon,
      visible: isModuleEnabled(enabledModules, MODULE_IDS.genagents) && can(GENAGENTS_PERMISSIONS.runnerManage),
      matchesNested: false,
    },
    {
      to: '/ai/chat',
      label: t('app.nav.aiChat'),
      icon: MessageSquareIcon,
      visible: isModuleEnabled(enabledModules, MODULE_IDS.genagents) && can(GENAGENTS_PERMISSIONS.adminChatUse),
      matchesNested: false,
    },
    {
      to: '/members',
      label: t('app.nav.members'),
      icon: UsersIcon,
      visible: can(PERMISSIONS.inviteRead) || can(PERMISSIONS.memberRead),
      matchesNested: true,
    },
    { to: '/assistants', label: t('app.nav.assistants'), icon: BotIcon, visible: true, matchesNested: false },
  ] as const

  return (
    <Sidebar variant="inset" collapsible="icon" mobileTitle={t('app.navigation')}>
      <SidebarHeader>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton size="lg" asChild>
              <Link to="/" onClick={() => setOpenMobile(false)}>
                <img src="/logo.svg" alt="" className="size-6" />
                <span className="truncate font-semibold">{instanceName}</span>
              </Link>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>
      <SidebarContent>
        <SidebarGroup>
          <SidebarGroupContent>
            <SidebarMenu>
              {navigationEntries
                .filter((entry) => entry.visible)
                .map((entry) => (
                  <SidebarMenuItem key={entry.to}>
                    <SidebarMenuButton
                      asChild
                      tooltip={entry.label}
                      isActive={Boolean(matchRoute({ to: entry.to, fuzzy: entry.matchesNested }))}
                      className="text-muted-foreground data-[active=true]:bg-background data-[active=true]:text-foreground data-[active=true]:shadow-xs data-[active=true]:ring-1 data-[active=true]:ring-sidebar-border data-[active=true]:[&>svg]:text-primary"
                    >
                      <Link to={entry.to} onClick={() => setOpenMobile(false)}>
                        <entry.icon />
                        <span>{entry.label}</span>
                      </Link>
                    </SidebarMenuButton>
                  </SidebarMenuItem>
                ))}
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
      </SidebarContent>
      <SidebarFooter>
        <UserMenu />
      </SidebarFooter>
    </Sidebar>
  )
}
