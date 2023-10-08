const wsURL = new URL('ws://localhost:8050/ws')
const sp = wsURL.searchParams
sp.append('pubkey', '0176e20484e5b58e1d1108943d7f161a2f71b4abc1f4d60b721b6f15887cf524')
sp.append('timestamp', '123')
sp.append('sign', 'YWJjZGUK')

// sp.append('peer_pubkey', 'b72fb8a3d67456a435ce55a4c5069100b445d761a6477f810d1502e03356403c')
// sp.append('call_type', 'caller')

const wrapReq = (cmd: string, request: any) : string => {
    return JSON.stringify([cmd, JSON.stringify(request)])
}

const wsc = new WebSocket(wsURL)
wsc.addEventListener('open', ev => {
    console.log('wsc open ok:', ev.type)

    wsc.send(wrapReq('CreateChat', {
        peer_pubkey:"b72fb8a3d67456a435ce55a4c5069100b445d761a6477f810d1502e03356403c",
        created_at: 123,
        display_name: 'david',
        avatar_url: 'https://nostr.how/images/nostrich-150.webp',
    }))

    const tid = setInterval(() => {
        if (wsc.readyState === WebSocket.OPEN) {
            wsc.send('ping')
        } else {
            console.log('wsc not open, clear interval')
            clearInterval(tid)
        }
    }, 3*1000)
})

wsc.addEventListener('message',ev => {
    console.log('wsc message data: ',  ev.data)
})
wsc.addEventListener('error', ev => {
    console.log("ws conn err", ev, new Date())
})

setTimeout(() => {
    console.log('closing')
    wsc.close(1000, 'bye bye')
    console.log('close ok')
}, 9*1000)
