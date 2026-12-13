package internal

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gogu-x/platform/store"
	"golang.org/x/crypto/bcrypt"
)

// MemoryRepository is an isolated in-memory per-project Repository used in unit tests.
type MemoryRepository struct {
	mu       sync.RWMutex
	meta     store.ProjectMeta
	servers  map[uint32]store.Server
	channels map[string]store.ChannelConfig
	accounts map[uint64]*store.Account
	orders   map[string]*store.Order
	events   []store.LoginEvent
	logs     []store.AuditLog
	nextUID  uint64
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		servers:  make(map[uint32]store.Server),
		channels: make(map[string]store.ChannelConfig),
		accounts: make(map[uint64]*store.Account),
		orders:   make(map[string]*store.Order),
		nextUID:  10000,
	}
}

func (m *MemoryRepository) Init(projectID, defaultName string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.meta.ID == "" {
		m.meta = store.DefaultProjectMeta(projectID, defaultName)
	}
	return nil
}

func (m *MemoryRepository) GetMeta(_ string) (*store.ProjectMeta, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	cp := m.meta
	cp.Login = append([]bool(nil), m.meta.Login...)
	cp.Auth.IPWhitelist = append([]string(nil), m.meta.Auth.IPWhitelist...)
	return &cp, nil
}

func (m *MemoryRepository) SaveMeta(meta *store.ProjectMeta) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.meta = *meta
	return nil
}

func (m *MemoryRepository) serversListLocked() []store.Server {
	list := make([]store.Server, 0, len(m.servers))
	for _, s := range m.servers {
		list = append(list, s)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list
}

func (m *MemoryRepository) GetSnapshot(_ string) (*store.ProjectSnapshot, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	servers := m.serversListLocked()
	channels := make([]store.ChannelConfig, 0, len(m.channels))
	for _, c := range m.channels {
		channels = append(channels, c)
	}
	sort.Slice(channels, func(i, j int) bool { return channels[i].Code < channels[j].Code })
	accounts := make([]store.Account, 0, len(m.accounts))
	for _, a := range m.accounts {
		accounts = append(accounts, *a)
	}
	sort.Slice(accounts, func(i, j int) bool { return accounts[i].UID > accounts[j].UID })
	return &store.ProjectSnapshot{
		ID: m.meta.ID, Name: m.meta.Name, Color: m.meta.Color, Enabled: m.meta.Enabled,
		Login: append([]bool(nil), m.meta.Login...), Rule: m.meta.Rule,
		Auth: m.meta.Auth, ChannelConfigs: channels, Servers: servers, Accounts: accounts,
		Events: append([]store.LoginEvent(nil), m.events...),
		Log:    append([]store.AuditLog(nil), m.logs...),
	}, nil
}

func (m *MemoryRepository) UpsertChannel(ch store.ChannelConfig, createOnly bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.channels[ch.Code]; ok && createOnly {
		return fmt.Errorf("%w: channel %s", ErrAlreadyExists, ch.Code)
	} else if !ok && !createOnly {
		return ErrNotFound
	}
	m.channels[ch.Code] = ch
	return nil
}

func (m *MemoryRepository) GetChannel(code string) (*store.ChannelConfig, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ch, ok := m.channels[code]
	if !ok {
		return nil, ErrNotFound
	}
	return &ch, nil
}

func (m *MemoryRepository) ListServers() ([]store.Server, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.serversListLocked(), nil
}

func (m *MemoryRepository) CreateAccount(channelCode, acc, openID, nickname, password string, sid uint32, channel int, white bool, clientInfo *store.ClientInfo) (*store.Account, store.ErrCode, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	channelCode = store.NormalizeChannelCode(channelCode)
	if sid == 0 || acc == "" {
		return nil, store.ErrCodeParam, fmt.Errorf("%w: account and server_id are required", ErrInvalidParam)
	}
	for _, existing := range m.accounts {
		if existing.ChannelCode == channelCode && strings.EqualFold(existing.Account, acc) && existing.ServerId == sid {
			return nil, store.ErrCodeUsernameExists, fmt.Errorf("%w: account %s", ErrAlreadyExists, acc)
		}
	}
	var hash string
	if password != "" {
		b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
		if err != nil {
			return nil, store.ErrCodeInternal, err
		}
		hash = string(b)
	}
	m.nextUID++
	if nickname == "" {
		nickname = acc
	}
	a := &store.Account{
		Account: acc, PasswordHash: hash, Nickname: nickname, UID: m.nextUID,
		CreatedAt: time.Now(), ServerId: sid, Channel: channel,
		ChannelCode: channelCode, OpenID: openID, White: white, ClientInfo: clientInfo,
		LastLogin: store.FormatStamp(time.Now()),
	}
	m.accounts[a.UID] = a
	cp := *a
	return &cp, store.ErrCodeOK, nil
}

func (m *MemoryRepository) FindAccount(channelCode, acc string, sid uint32) (*store.Account, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	channelCode = store.NormalizeChannelCode(channelCode)
	for _, a := range m.accounts {
		if a.ChannelCode == channelCode && a.Account == acc && a.ServerId == sid {
			cp := *a
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemoryRepository) GetAccountByUID(uid uint64) (*store.Account, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	a, ok := m.accounts[uid]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *a
	return &cp, nil
}

func (m *MemoryRepository) MarkAccountLogin(uid uint64, online bool, stamp string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.accounts[uid]
	if !ok {
		return ErrNotFound
	}
	a.Online = online
	a.LastLogin = stamp
	return nil
}

func (m *MemoryRepository) GetServerAccounts(channelCode, acc string) ([]store.ServerAccountItem, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]store.ServerAccountItem, 0)
	norm := store.NormalizeChannelCode(channelCode)
	for _, a := range m.accounts {
		if a.Account == acc && store.NormalizeChannelCode(a.ChannelCode) == norm {
			out = append(out, store.ServerAccountItem{ServerID: a.ServerId, UID: a.UID})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ServerID < out[j].ServerID })
	return out, nil
}

func (m *MemoryRepository) BulkUpdateAccounts(uids []uint64, action store.Operation) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for _, uid := range uids {
		a, ok := m.accounts[uid]
		if !ok {
			continue
		}
		count++
		switch action {
		case store.OpWhitelistAdd:
			a.White = true
		case store.OpWhitelistRemove:
			a.White = false
		case store.OpLoginBlock:
			a.Blocked = true
			a.Online = false
		case store.OpLoginUnblock:
			a.Blocked = false
		case store.OpForceOffline:
			a.Online = false
		default:
			return 0, fmt.Errorf("%w: unknown action %s", ErrInvalidParam, action)
		}
	}
	return count, nil
}

func (m *MemoryRepository) SimulateLogin(uid uint64) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.accounts[uid]
	if !ok {
		return "", ErrNotFound
	}
	why := CheckDenied(&m.meta, m.serversListLocked(), a)
	result := store.ResultLoginSuccess
	if why != "" {
		result = why
	}
	now := store.FormatStamp(time.Now())
	a.Online = why == ""
	a.LastLogin = now
	m.events = append([]store.LoginEvent{{Time: now, UID: a.UID, SID: a.ServerId, Account: a.Account, Channel: a.Channel, Result: result}}, m.events...)
	return result, nil
}

func (m *MemoryRepository) AppendLoginEvent(ev store.LoginEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append([]store.LoginEvent{ev}, m.events...)
	return nil
}

func (m *MemoryRepository) AppendAuditLog(entry store.AuditLog) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.logs = append([]store.AuditLog{entry}, m.logs...)
	return nil
}

func (m *MemoryRepository) SaveOrder(order store.Order) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := order
	m.orders[order.OrderID] = &cp
	return nil
}

func (m *MemoryRepository) QueryOrder(orderID string) (*store.Order, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	o, ok := m.orders[orderID]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *o
	return &cp, nil
}

func (m *MemoryRepository) DeliverOrder(orderID, channelOrderID string) store.ErrCode {
	m.mu.Lock()
	defer m.mu.Unlock()
	o, ok := m.orders[orderID]
	if !ok {
		return store.ErrCodeOrderNotFound
	}
	o.Status = store.OrderStatusPaid
	if channelOrderID != "" {
		o.ChannelOrderID = channelOrderID
	}
	o.UpdatedAt = time.Now()
	return store.ErrCodeOK
}
