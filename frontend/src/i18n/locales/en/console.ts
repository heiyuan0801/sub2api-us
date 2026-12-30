import adminAccessKeys from './adminAccessKeys'
import mcp from './mcp'
import desktopAuth from './desktopAuth'
import mobileAuth from './mobileAuth'
import dashboard from './dashboard'
import channelMonitorV2 from './channelMonitorV2'
import batchImage from './batchImage'
import admin from './admin'
import misc from './misc'
import rewards from './rewards'
import operations from './operations'
import planOps from './planOps'
import tickets from './tickets'
import teams from './teams'
import cluster from './cluster'
import usdt from './usdt'

export default {
  ...planOps,
  ...cluster,
  adminAccessKeys,
  mcp,
  desktopAuth,
  mobileAuth,
  ...dashboard,
  ...channelMonitorV2,
  ...batchImage,
  admin,
  ...misc,
  rewards,
  operations,
  tickets,
  teams,
  usdt,
}
