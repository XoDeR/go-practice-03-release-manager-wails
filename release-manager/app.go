package main

import (
	"context"
	"fmt"
	"release-manager/config"
	get_recent_commits "release-manager/get-recent-commits"
	run_remote_sql "release-manager/run-remote-sql"
	sync_plugin_texts "release-manager/sync-plugin-texts"
	trigger_pipeline "release-manager/trigger-pipeline"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

func (a *App) TriggerPipeline(creds trigger_pipeline.BitbucketCreds) string {
	return trigger_pipeline.Trigger(creds)
}

func (a *App) SaveConfig(creds trigger_pipeline.BitbucketCreds) error {
	return config.SaveConfig(creds)
}

func (a *App) LoadConfig() trigger_pipeline.BitbucketCreds {
	return config.LoadConfig()
}

func (a *App) SyncPluginTexts(accUrl, prodUrl, username, password, optionName string) string {
	return sync_plugin_texts.SyncPluginTexts(accUrl, prodUrl, username, password, optionName)
}

func (a *App) GetRecentCommits(path string, count int) ([]string, error) {
	return get_recent_commits.GetRecentCommits(path, count)
}

func (a *App) RunRemoteSQL(sshHost, sshUser, sshPass, dbUser, dbPass, dbName, sqlQuery string) (string, error) {
	return run_remote_sql.RunRemoteSQL(sshHost, sshUser, sshPass, dbUser, dbPass, dbName, sqlQuery)
}

func (a *App) RunRemoteSQLDummy() (string, error) {
	return "", fmt.Errorf("some SQL error")
}

func (a *App) ProcessRelease() {
	// Notify UI we started
	runtime.EventsEmit(a.ctx, "log_update", "🔄 Initializing SSH Tunnel...")

	// Run SQL Task
	_, err := a.RunRemoteSQLDummy()
	if err != nil {
		runtime.EventsEmit(a.ctx, "log_update", "❌ SQL Error: "+err.Error())
		return
	}
	runtime.EventsEmit(a.ctx, "log_update", "✅ DB Sync Complete.")

	// Trigger Pipeline
	runtime.EventsEmit(a.ctx, "log_update", "📡 Triggering Bitbucket Pipeline...")
	// ... logic ...
}
