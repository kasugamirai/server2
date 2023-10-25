import {AlicePubKey, BobPubKey, Cmd, apiPath, wrapReq} from "./defs.ts";

// 模拟被叫流程

const wsURLBob = new URL(apiPath)
const sp2 = wsURLBob.searchParams
sp2.append('pubkey', BobPubKey)
sp2.append('timestamp', '123')
sp2.append('sign', 'YWJjZGUK')
sp2.append('role', 'callee')
const wscBob = new WebSocket(wsURLBob)
wscBob.addEventListener('open', ev => {
    console.log('bob wsc open ok:', ev.type)
    const roomIDs = prompt('please input room id.')

    wscBob.send(wrapReq(Cmd.CmdAcceptChat, {
        room_id: roomIDs,
        display_name: 'bob',
        avatar_url: 'https://nostr.how/images/nostrich-150.webp',
        peer_pubkey: AlicePubKey,
    }))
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
