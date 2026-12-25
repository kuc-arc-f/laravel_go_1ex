import React, { useState , useEffect } from 'react';
import { User, Mail, Lock , LogIn } from "lucide-react";
import LibAuth from '../lib/LibAuth'
import Config from '../config'
import Head from "../components/Head";

export default function Page() {
  useEffect(() => {
    LibAuth.isValidLogin();
  }, []);

  const logout = () => {
    console.log("#logout")
    LibAuth.logout();
  }

  return (
    <div className="min-h-screen bg-neutral-50 p-4">
      <Head />
      <div className="p-4">HOME</div>
      <hr />
      <button onClick={()=>{logout();}}>[ logout ]</button>
    </div>
  );

}

