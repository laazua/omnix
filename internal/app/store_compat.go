package app

import "omnix/internal/store"

var dbPath = store.DBPath

func envOr(key, fallback string) string { return store.EnvOr(key, fallback) }
func initDB() error {
	store.DBPath = dbPath
	return store.InitDB()
}
func initAdmin(u, p string) (string, error)  { return store.InitAdmin(u, p) }
func createUser(u, p, role string) error     { return store.CreateUser(u, p, role) }
func getUser(username string) (*User, error) { return store.GetUser(username) }
func listUsers() ([]User, error)             { return store.ListUsers() }
func createResource(data map[string]string, actor string) (int64, []string, error) {
	return store.CreateResource(data, actor)
}
func updateResource(resourceID int64, data map[string]string, actor string) (map[string]any, []string, error) {
	return store.UpdateResource(resourceID, data, actor)
}
func deleteResource(resourceID int64, actor string) (bool, error) {
	return store.DeleteResource(resourceID, actor)
}
func getResource(resourceID int64) (*Resource, error) { return store.GetResource(resourceID) }
func listResources(q, rtype, status, department, holding, expiring string) ([]Resource, error) {
	return store.ListResources(q, rtype, status, department, holding, expiring)
}
func findResourceByProviderExternal(provider, externalID string) (*Resource, error) {
	return store.FindResourceByProviderExternal(provider, externalID)
}
func findResourceByAccountExternal(accountID int64, externalID string) (*Resource, error) {
	return store.FindResourceByAccountExternal(accountID, externalID)
}
func upsertSyncedResource(data map[string]string, actor string) (string, error) {
	return store.UpsertSyncedResource(data, actor)
}
func upsertSyncedResourceForAccount(cloudAccountID int64, data map[string]string, actor string) (string, error) {
	return store.UpsertSyncedResourceForAccount(cloudAccountID, data, actor)
}
func importCSV(rows []map[string]string, actor string) (int, []string, error) {
	return store.ImportCSV(rows, actor)
}
func listLogs(resourceID int64) ([]Log, error)             { return store.ListLogs(resourceID) }
func listActionLogs(resourceID int64) ([]ActionLog, error) { return store.ListActionLogs(resourceID) }
func getActionLog(id int64) (*ActionLog, error)            { return store.GetActionLog(id) }
func updateActionLogStatus(id int64, status, reason string) error {
	return store.UpdateActionLogStatus(id, status, reason)
}
func randomToken() (string, error) { return store.RandomToken() }
func addActionLog(resourceID int64, actor, actionID, actionName, provider, connector, targetURL, status, reason string) error {
	return store.AddActionLog(resourceID, actor, actionID, actionName, provider, connector, targetURL, status, reason)
}
func insertActionLog(resourceID int64, actor, actionID, actionName, provider, connector, targetURL, status, reason, token string) (int64, string, error) {
	return store.InsertActionLog(resourceID, actor, actionID, actionName, provider, connector, targetURL, status, reason, token)
}
func addTicketLog(ticketID int64, actor, action string, changes map[string]any) error {
	// ticket log is handled inside store transaction; wrapper kept for compatibility
	return nil
}
func listTicketLogs(ticketID int64) ([]Log, error) { return store.ListTicketLogs(ticketID) }
func listTickets(requester, status, ttype string) ([]Ticket, error) {
	return store.ListTickets(requester, status, ttype)
}
func getTicket(id int64) (*Ticket, error)               { return store.GetTicket(id) }
func approveTicket(id int64, actor string) error        { return store.ApproveTicket(id, actor) }
func rejectTicket(id int64, actor, reason string) error { return store.RejectTicket(id, actor, reason) }
func startTicket(id int64, actor string) error          { return store.StartTicket(id, actor) }
func fulfillTicket(id int64, actor string, resourceID *int64) error {
	return store.FulfillTicket(id, actor, resourceID)
}
func cancelTicket(id int64, actor string) error { return store.CancelTicket(id, actor) }
func createRelease(resourceID int64, requester string) (int64, error) {
	return store.CreateRelease(resourceID, requester)
}
func createApplication(data map[string]string, requester string) (int64, error) {
	return store.CreateApplication(data, requester)
}
func listDepartments() ([]string, error) { return store.ListDepartments() }
func createCloudAccount(name, provider, accessKeyID, secret string, regions []string, enabled bool) (int64, error) {
	return store.CreateCloudAccount(name, provider, accessKeyID, secret, regions, enabled)
}
func listCloudAccounts() ([]CloudAccount, error)      { return store.ListCloudAccounts() }
func getCloudAccount(id int64) (*CloudAccount, error) { return store.GetCloudAccount(id) }
func getCloudAccountSecret(id int64) (string, error)  { return store.GetCloudAccountSecret(id) }
func updateCloudAccount(id int64, name, provider, accessKeyID, secret string, regions []string, enabled bool) (*CloudAccount, error) {
	return store.UpdateCloudAccount(id, name, provider, accessKeyID, secret, regions, enabled)
}
func deleteCloudAccount(id int64) error                  { return store.DeleteCloudAccount(id) }
func encryptSecret(plain string) (string, string, error) { return store.EncryptSecret(plain) }
func decryptSecret(ciphertext, nonce string) (string, error) {
	return store.DecryptSecret(ciphertext, nonce)
}
func maskAccessKey(id string) string         { return store.MaskAccessKey(id) }
func normalizeRegions(in []string) []string  { return store.NormalizeRegions(in) }
func parseRegionsJSON(s string) []string     { return store.ParseRegionsJSON(s) }
func marshalRegions(regions []string) string { return store.MarshalRegions(regions) }
func validateCloudAccount(name, provider, accessKeyID string, regions []string) []string {
	return store.ValidateCloudAccount(name, provider, accessKeyID, regions)
}
func providerDisplayName(code string) string       { return store.ProviderDisplayName(code) }
func resourceColumn(r Resource, col string) string { return store.ResourceColumn(r, col) }
func verifyPassword(password, stored string) bool  { return store.VerifyPassword(password, stored) }
func hashPassword(password string) (string, error) { return store.HashPassword(password) }
