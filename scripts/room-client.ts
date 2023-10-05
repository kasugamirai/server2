console.log('hello de no')

const wsc = new WebSocket('ws://localhost:8050')
wsc.addEventListener('open', ev => {
    console.log('wsc open ok:', ev)
    wsc.send('hello world')
})

wsc.addEventListener('message',ev => {
    console.log('wsc message: ', ev)
})

setTimeout(() => {
    console.log('closing')
    wsc.close(1000, 'bye bye')
}, 3000)
