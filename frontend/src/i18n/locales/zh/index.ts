import { deepMergeMessages } from '../mergeMessages'
import publicMessages from './public'
import consoleMessages from './console'

export default {
  ...publicMessages,
  ...consoleMessages,
  keys: {
    ...publicMessages.keys,
    ...consoleMessages.keys,
  },
  planOps: {
    ...publicMessages.planOps,
    ...consoleMessages.planOps,
  },
  admin: deepMergeMessages(publicMessages.admin, consoleMessages.admin) as typeof consoleMessages.admin,
  availableChannels: deepMergeMessages(
    publicMessages.availableChannels,
    consoleMessages.availableChannels
  ) as typeof consoleMessages.availableChannels,
}
