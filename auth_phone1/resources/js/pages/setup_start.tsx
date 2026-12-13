import React, { useState , useEffect } from 'react';
import { Mail, Lock, LogIn } from 'lucide-react';
import LibAuth from '../lib/LibAuth'
import Config from '../config'


export default function Page() {
  const [email, setEmail] = useState('');
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [imgSrc, setImgSrc] = useState('');
  const [auth2Disp, setAuth2Disp] = useState('');
  const [errMsg, setErrMsg] = useState("");

  const apiHandle = async function(path, body){
    console.log("#apiHandle")
    console.log(body)
    const r = await fetch(path, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body || {}),
    });
    const data = await r.json().catch(() => ({}));
    if (!r.ok) throw new Error(data.error || 'エラー');
    return data;    
  }
  const say = (m) => { $('msg').textContent = m || ''; };

  useEffect(() => {
    (async() => {
      try{
        const value = LibAuth.getCookieValue(Config.COOKIE_AUTH_1_KEY)
        console.log('value=', value);
        const token = LibAuth.getCookieValue(Config.COOKIE_AUTH_TOKEN)
        console.log('token=', token);
        const resp = await fetch('/api/otp/setup', {
          method: 'POST', // リクエストメソッドを指定
          headers: {
            'Authorization': ` Bearer ${token}`,
            'Content-Type': 'application/json'
          },
          body: JSON.stringify({})
        });
        if (!resp.ok) {
          const msgTest = await response.text();
          console.log('msgTest:', msgTest);
          throw new Error(`HTTPエラー! ステータス: ${response.status}`);
        }
        const result = await resp.json();
        console.log('成功:', result.data);        
        if(result.data < 0){
          alert("error")
          return;
        }
        //console.log(resp);
        //return;
        const res2 = await fetch(Config.EXTERNAL_API_URL + '/api/otp/qrcode?format=json', {
          method: 'GET', // リクエストメソッドを指定
          headers: {
            'Authorization': ` Bearer ${token}`
          },
        });
        if (!res2.ok) {
          const msgTest = await res2.text();
          console.log('msgTest:', msgTest);
          throw new Error(`HTTPエラー! ステータス: ${res2.status}`);
        }
        const ret2 = await res2.json();
        console.log('成功:', ret2.data);        
        if(ret2.ret < 0){
          alert("error")
          return;
        }
        console.log("#res2.data.data");
        const res2data = JSON.parse(ret2.data);
        console.log(res2data);        
        const json3 = JSON.parse(res2data.data)
        console.log("#json3");
        console.log("data_url=", json3.data_url);
        setImgSrc(json3.data_url);
      }catch(e){console.log(e)}
    })();   
  }, []);

  const enable = async() => {
    console.log("#enable");
    setErrMsg("")
    try{
      const value = LibAuth.getCookieValue(Config.COOKIE_AUTH_1_KEY)
      console.log('value=', value);
      if(!value){ 
        console.log("Cookie not found, redirecting to /login");
        return;
      }     
      const token = LibAuth.getCookieValue(Config.COOKIE_AUTH_TOKEN)
      console.log('token=', token);       
      //code_6  /api/otp/verify
      const element = document.getElementById('code_6') as HTMLInputElement;
      console.log("code_6=", element.value);
      const data = {
        code: element.value,
      };     
      const response = await fetch(Config.EXTERNAL_API_URL + '/api/otp/verify', {
        method: 'POST', // リクエストメソッドを指定
        headers: {
          'Authorization': ` Bearer ${token}`,
          'Content-Type': 'application/json'
        },
        body: JSON.stringify(data)
      });
      ///api/otp/verify
      if (!response.ok) {
        const msgTest = await response.text();
        console.log('msgTest:', msgTest);
        throw new Error(`HTTPエラー! ステータス: ${response.status}`);
      }
      // 返ってきたJSONデータを解析
      const result = await response.json();
      console.log('成功:', result);
      const json2 = JSON.parse(result.data);
      console.log('#json2');
      console.log(json2 );
      if(json2.ret < 0){
        setErrMsg(json2.message)
        alert("error")
        return
      }
      LibAuth.setCookie(Config.COOKIE_AUTH_2_KEY, value , 30);
      location.href = "/";
    }catch(e){  console.log(e)}

  }

  const logout = async() => {
    console.log("#logout");
    try{
      LibAuth.logout();
    }catch(e){  console.log(e)}

  }

  return (
    <div className="min-h-screen bg-neutral-50 flex flex-col items-center justify-center p-4">
      <div className="w-full max-w-md bg-white rounded-2xl shadow-sm border border-neutral-200 p-8">
        <div className="w-full text-center mb-2 text-lg">{username}</div>
        <div className="text-center mb-8">
          <h1 className="text-2xl font-semibold text-neutral-900 mb-2">2段階認証</h1>
          <p className="text-neutral-500 text-sm"></p>
        </div>

        {imgSrc ? (
          <div id="setupArea" >
            <p className="py-2">認証アプリで QR を読み取り、表示された 6 桁コードを入力してください。</p>
            <img src={`${imgSrc}`} alt="TOTP QR code" width="240" height="240" />
            <hr />
            <p>手入力キー: <code id="mk"></code></p>
            <input id="code_6" inputMode="numeric" maxLength="6" placeholder="6 桁コード" 
            className="p-2 border border-gray-300 rounded" /><br />
            <hr className="my-2"/>
            {/* error-text */}
            <div>  
              {(errMsg !=="") ? (<div className="text-red-600">
                {errMsg}
              </div>
              ):(<></>)}
            </div>
            <button onClick={()=>{enable();}} 
            className="mb-2 bg-blue-500 hover:bg-blue-700 text-white font-bold py-2 px-4 rounded" 
            >コード登録</button>
            < hr />
            <button onClick={()=>{ logout();}} 
            className="my-2 bg-blue-500 hover:bg-blue-700 text-white font-bold py-2 px-4 rounded" 
            >ログアウト</button>
          </div>
        ) : (<></>)}        

        <div className="mt-8 text-center text-sm text-neutral-500">
        </div>
      </div>
    </div>
  );
}