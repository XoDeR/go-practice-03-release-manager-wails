import React, { useEffect, useState } from 'react';
import { LoadConfig, SaveConfig, TriggerPipeline } from '../../wailsjs/go/main/App';

function RunTriggerPipeline() {
  const [creds, setCreds] = useState({
    username: '',
    appPassword: '',
    workspace: '',
    repoSlug: '',
    branch: 'master'
  });
  const [status, setStatus] = useState('');

  const handleChange = (e) => {
    setCreds({ ...creds, [e.target.name]: e.target.value });
  };

  const handleRun = async () => {
    setStatus('Saving & Triggering...');
    await SaveConfig(creds); // Save them for next time
    const result = await TriggerPipeline(creds);
    setStatus(result);
  };

  useEffect(() => {
    // Load saved credentials on startup
    LoadConfig().then((savedCreds) => {
        if (savedCreds) setCreds(savedCreds);
    });
}, []);

  return (
    <div style={{ padding: '20px', display: 'flex', flexDirection: 'column', gap: '10px' }}>
      <h3>Bitbucket Pipeline Release</h3>
      <input name="username" placeholder="Username" onChange={handleChange} />
      <input name="appPassword" type="password" placeholder="App Password" onChange={handleChange} />
      <input name="workspace" placeholder="Workspace ID" onChange={handleChange} />
      <input name="repoSlug" placeholder="Repo Slug" onChange={handleChange} />
      <input name="branch" placeholder="Branch (e.g. master)" defaultValue="master" onChange={handleChange} />
      
      <button onClick={handleRun} style={{ marginTop: '10px', cursor: 'pointer' }}>
        Run Pipeline
      </button>
      
      {status && <p><strong>Status:</strong> {status}</p>}
    </div>
  );
}

export default RunTriggerPipeline;