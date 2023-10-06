const wsURL = new URL('ws://localhost:8050/ws')
const sp = wsURL.searchParams
sp.append('pubkey', '123abc')
sp.append('displayName', '  david   ')
sp.append('avatarURL', 'https://a.jpg')

sp.append('calleePubKey', '123abcdef')

sp.append('timestamp', '123')
sp.append('sign', 'YWJjZGUK')

const wsc = new WebSocket(wsURL)
wsc.addEventListener('open', ev => {
    console.log('wsc open ok:', ev.type)
    wsc.send('hello world')
})

wsc.addEventListener('message',ev => {
    console.log('wsc message data: ',  ev.data)
})
wsc.addEventListener('error', ev => {
    console.log("ws conn err", ev)
})

setTimeout(() => {
    console.log('closing')
    wsc.close(1000, 'bye bye')
}, 3000)
