const Cmd = {
    CmdCreateChat: "CreateCall",
    CmdAcceptChat: "AcceptCall",
    CmdRejectChat: "RejectCall",
    CmdCancelChat: "CancelCall",
    CmdEndChat: "EndCall",

    NotifyAcceptChat: "NotifyAcceptCall",
    NotifyRejectChat: "NotifyRejectCall",
    NotifyCancelChat: "NotifyCancelCall",
    NotifyEndChat: "NotifyEndCall",
}

const apiPath = 'ws://localhost:8050/ws'
// const apiPath = 'wss://chat-dev.freefrom.space/ws'

const AlicePubKey = 'b72fb8a3d67456a435ce55a4c5069100b445d761a6477f810d1502e03356403c'
const BobPubKey = '0176e20484e5b58e1d1108943d7f161a2f71b4abc1f4d60b721b6f15887cf524'

// 模拟主叫流程
const wsURLAlice = new URL(apiPath)
const sp = wsURLAlice.searchParams
sp.append('pubkey', AlicePubKey)
sp.append('timestamp', '123')
sp.append('sign', 'YWJjZGUK')
sp.append('role', 'caller')

// sp.append('peer_pubkey', 'b72fb8a3d67456a435ce55a4c5069100b445d761a6477f810d1502e03356403c')
// sp.append('call_type', 'caller')

const wrapReq = (cmd: string, request: object): string => {
    console.info('sending msg: ', cmd, request)
    return JSON.stringify([cmd, JSON.stringify(request)])
}


const wscAlice = new WebSocket(wsURLAlice)
wscAlice.addEventListener('open', ev => {
    console.log('wsc open ok:', ev.type)

    wscAlice.send(wrapReq(Cmd.CmdCreateChat, {
        display_name: 'alice',
        // avatar_url: 'https://nostr.how/images/nostrich-150.webp',
        avatar_url: '',
        created_at: 123,
        peer_pubkey: BobPubKey,
    }))

    const tid = setInterval(() => {
        if (wscAlice.readyState === WebSocket.OPEN) {
            wscAlice.send('ping')
        } else {
            clearInterval(tid)
        }
    }, 3 * 1000)
})

const shareState = {
    roomID: undefined,
    aliceToken: '',
    bobToken: '',
}

wscAlice.addEventListener('message', ev => {
    const resp = JSON.parse(ev.data)
    console.log('on alice msg: ', resp)
    if (resp.cmd === Cmd.CmdCreateChat && resp.data.content != null ) {
        shareState.roomID = resp.data.content.room_id
        shareState.aliceToken = resp.data.content.token
    }
})
wscAlice.addEventListener('error', ev => {
    console.log("ws conn err", ev, new Date())
})

setTimeout(() => {
    console.log('closing')
    wscAlice.close(1000, 'bye bye')
    console.log('close ok')
}, 10 * 1000)

// 模拟被叫流程

setTimeout(() => {
    const wsURLBob = new URL(apiPath)
    const sp2 = wsURLBob.searchParams
    sp2.append('pubkey', BobPubKey)
    sp2.append('timestamp', '123')
    sp2.append('sign', 'YWJjZGUK')
    sp2.append('role', 'callee')
    const wscBob = new WebSocket(wsURLBob)
    wscBob.addEventListener('open', ev => {
        console.log('bob wsc open ok:', ev.type)
        if (shareState.roomID !== undefined) {
            wscBob.send(wrapReq(Cmd.CmdAcceptChat, {
                room_id: shareState.roomID,
                display_name: 'bob',
                avatar_url: 'https://nostr.how/images/nostrich-150.webp',
                peer_pubkey: AlicePubKey,
            }))
        } else {
            wscBob.close()
            return
        }
        const tid = setInterval(() => {
            if (wscBob.readyState === WebSocket.OPEN) {
                wscBob.send('ping')
            } else {
                clearInterval(tid)
            }
        }, 3 * 1000)
    })
    wscBob.addEventListener('message', ev => {
        const resp = JSON.parse(ev.data)
        console.log('bob msg: ', resp)
    })
}, 2000)
