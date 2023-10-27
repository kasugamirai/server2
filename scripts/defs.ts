export const Cmd = {
    CmdCreateChat: "CreateCall",
    CmdAcceptChat: "AcceptCall",
    CmdRejectChat: "RejectCall",
    CmdCancelChat: "CancelCall",
    CmdEndChat: "EndCall",
    CmdRestoreCall : "RestoreCall",

    NotifyAcceptChat: "NotifyAcceptCall",
    NotifyRejectChat: "NotifyRejectCall",
    NotifyCancelChat: "NotifyCancelCall",
    NotifyEndChat: "NotifyEndCall",
}

export const apiPath = 'ws://localhost:8050/ws'
// const apiPath = 'wss://chat-dev.freefrom.space/ws'

export const AlicePubKey = 'b72fb8a3d67456a435ce55a4c5069100b445d761a6477f810d1502e03356403c'
export const BobPubKey = '0176e20484e5b58e1d1108943d7f161a2f71b4abc1f4d60b721b6f15887cf524'

export const wrapReq = (cmd: string, request: object): string => {
    console.info('sending msg: ', cmd, request)
    return JSON.stringify([cmd, JSON.stringify(request)])
}
