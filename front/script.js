const socket = new WebSocket('ws://localhost:8081/ws');
const img = document.getElementById('img');

socket.onmessage = function(event) {
    img.src = event.data; 
};

socket.onerror = function(error) {
    console.error('WebSocket Error:', error);
};

socket.onclose = function() {
    console.log('Соединение закрыто');
};