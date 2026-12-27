// 閲覧者の IP を x-viewer-ip ヘッダーに入れて、オリジンに渡す。
// クライアントが同じ名前のヘッダーを送ってきても上書きする。
function handler(event) {
    var request = event.request;
    request.headers['x-viewer-ip'] = { value: event.viewer.ip };
    return request;
}
