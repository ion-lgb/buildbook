package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"buildbook/internal/model"
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/style"
	"github.com/vivaui/viva/ui"
)

func (a *buildBookApp) viewSettings(c ui.C) {
	ui.Column(c).Fill().Pad(16).Gap(12).Children(func() {
		// Sub-tab switcher
		ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
			ui.Choice(c, &a.settingsSubTab, []settingsTab{settingsDict, settingsWebDAV, settingsBackup}, func(t settingsTab) string {
				switch t {
				case settingsDict:
					return "词库纠错"
				case settingsWebDAV:
					return "WebDAV 云同步"
				default:
					return "本地备份与恢复"
				}
			})
			ui.Spacer(c)
		})

		switch a.settingsSubTab {
		case settingsDict:
			a.viewSettingsDict(c)
		case settingsWebDAV:
			a.viewSettingsWebDAV(c)
		case settingsBackup:
			a.viewSettingsBackup(c)
		}
	})
}

// --- Sub-tab 1: Dictionary Management ---

func (a *buildBookApp) selectedDictItem() *model.DictItemDTO {
	idx := a.dictTable.Selected()
	if idx >= 0 && idx < len(a.dictItems) {
		return &a.dictItems[idx]
	}
	return nil
}

func (a *buildBookApp) openDictEdit(item model.DictItemDTO) {
	a.dictEditingItem = item
	a.dictEditingValue = item.Value
	a.dictSyncHistory = true
	a.dictEditOpen = true
}

func (a *buildBookApp) viewSettingsDict(c ui.C) {
	theme := c.Theme()
	ui.Column(c).
		Grow(1).
		FillWidth().
		Radius(10).
		Background(theme.Card).
		Border(1, theme.Border).
		Clip().
		Children(func() {
			ui.Column(c).FillWidth().Pad(14).Gap(10).Children(func() {
				ui.Row(c).FillWidth().Items(ui.Center).Gap(12).Children(func() {
					ui.Column(c).Gap(2).Grow(1).Children(func() {
						ui.Text(c, "联想词库纠错与管理").FontSize(14).Bold()
						ui.Text(c, "修改错别字词条时，若目标正确词条已存在，系统会自动合并两者的使用频次").FontSize(11).Muted()
					})
					ui.TextField(c, &a.dictSearchQuery, "筛选词条", "筛选词条关键词...").Width(240)
				})

				// Category chips
				dictCats := []struct {
					key   string
					label string
				}{
					{"all", "全部"},
					{model.DictTypeSalesperson, "业务"},
					{model.DictTypeCustomer, "客户"},
					{model.DictTypeOperator, "操作员"},
					{model.DictTypeSystem, "系统"},
				}
				for _, cat := range model.HardwareCategories {
					dictCats = append(dictCats, struct {
						key   string
						label string
					}{model.HardwareDictType(cat), cat})
				}
				ui.Flow(c).FillWidth().Gap(6).Children(func() {
					for _, dc := range dictCats {
						item := dc
						c.Key("dict:" + item.key)
						btn := ui.Button(c, item.label)
						if a.dictFilterType != item.key {
							btn.Outline()
						}
						if btn.Clicked() {
							a.dictFilterType = item.key
							_ = a.refreshDictList()
						}
					}
				})

				if a.currentDictKey() != a.lastDictKey {
					_ = a.refreshDictList()
				}
			})

			ui.Divider(c).FillWidth()

			if sel := a.selectedDictItem(); sel != nil {
				ui.Row(c).FillWidth().PadX(14).PadY(8).Gap(8).Background(theme.CardElevated).Items(ui.Center).Children(func() {
					ui.Textf(c, "当前选中：[%s] %s（使用 %d 次）",
						dictTypeDisplayName(sel.DictType), sel.Value, sel.UseCount).FontSize(12).Bold().Ellipsis().Grow(1)
					if ui.Button(c, "纠错 / 合并").Outline().Clicked() {
						a.openDictEdit(*sel)
					}
					if ui.Button(c, "删除").DestructiveOutline().Clicked() {
						a.pendingDeleteDic = *sel
						a.dictDeleteOpen = true
					}
				})
				ui.Divider(c).FillWidth()
			}

			if len(a.dictItems) == 0 {
				ui.Column(c).Grow(1).FillWidth().Justify(ui.Center).Items(ui.Center).Children(func() {
					ui.Text(c, "暂无匹配的词库词条").FontSize(13).Muted()
				})
			} else {
				dictVBar := ui.ID(c)
				dictHBar := ui.ID(c)
				tbl := ui.Table(c, &a.dictTable, ui.TableSpec{
					Source: &a.dictSource,
					Columns: []ui.TableColumn{
						{Title: "分类", Width: 96},
						{Title: "词条内容"},
						{Title: "使用次数", Width: 90, Alignment: style.TableAlignRight},
						{Title: "最近使用", Width: 170},
					},
					Striped:                  true,
					RowHeight:                36,
					FontSize:                 12,
					Scrollbar:                dictVBar,
					HorizontalScrollbar:      dictHBar,
					ScrollbarLabel:           "词库纵向滚动条",
					HorizontalScrollbarLabel: "词库横向滚动条",
					ScrollbarSize:            10,
					ScrollbarGutter:          14,
				}).Grow(1).FillWidth()
				if tbl.DoubleClicked() {
					if sel := a.selectedDictItem(); sel != nil {
						a.openDictEdit(*sel)
					}
				}
			}
		})
}

func (a *buildBookApp) viewDictEditModal(c ui.C) {
	ui.Modal(c, &a.dictEditOpen, "词条纠错 / 合并", ui.ModalSpec{
		Description: fmt.Sprintf("原词条：[%s] %s（若输入已有词条则自动合并频次）",
			dictTypeDisplayName(a.dictEditingItem.DictType), a.dictEditingItem.Value),
		Width: 460,
	}, func() {
		ui.Column(c).FillWidth().Gap(10).Children(func() {
			tf := ui.TextField(c, &a.dictEditingValue, "新词条内容", "输入正确的词条内容").FillWidth()
			if tf.Submitted() {
				a.saveDictEdit()
			}
			ui.Checkbox(c, &a.dictSyncHistory, "同步修正历史装机单中的此名称")
		})
	}, func() {
		if ui.Button(c, "取消").Outline().Clicked() {
			a.dictEditOpen = false
		}
		if ui.Button(c, "保存").Clicked() {
			a.saveDictEdit()
		}
	})
}

func (a *buildBookApp) saveDictEdit() {
	nextVal := strings.TrimSpace(a.dictEditingValue)
	if nextVal == "" {
		a.toaster.Show("词条内容不能为空", "", ui.ToastError)
		return
	}
	if err := a.dictSvc.UpdateDictItemWithSync(a.dictEditingItem.ID, nextVal, a.dictSyncHistory); err != nil {
		a.toaster.Show("更新词条失败", err.Error(), ui.ToastError)
		return
	}
	syncFlag := a.dictSyncHistory
	a.dictEditOpen = false
	_ = a.reloadAll()
	a.scheduleWebDAVAutoUpload()
	if syncFlag {
		a.toaster.Show("词条已更新并同步历史装机单", nextVal, ui.ToastSuccess)
	} else {
		a.toaster.Show("词条已更新", nextVal, ui.ToastSuccess)
	}
}

func (a *buildBookApp) viewDictDeleteModal(c ui.C) {
	msg := fmt.Sprintf("将从联想词库中移除「%s」，后续录入时不会再联想此词条（不影响已保存的装机单）。", a.pendingDeleteDic.Value)
	ui.Modal(c, &a.dictDeleteOpen, "确认删除词条？", ui.ModalSpec{
		Description: msg,
		Width:       420,
	}, nil, func() {
		if ui.Button(c, "取消").Outline().Clicked() {
			a.dictDeleteOpen = false
		}
		if ui.Button(c, "确认删除").Destructive().Clicked() {
			val := a.pendingDeleteDic.Value
			err := a.dictSvc.DeleteDictItem(a.pendingDeleteDic.ID)
			a.dictDeleteOpen = false
			if err != nil {
				a.toaster.Show("删除词条失败", err.Error(), ui.ToastError)
				return
			}
			_ = a.refreshDict()
			_ = a.refreshDictList()
			a.scheduleWebDAVAutoUpload()
			a.toaster.Show("已删除词条", val, ui.ToastSuccess)
		}
	})
}

// --- Sub-tab 2: WebDAV Cloud Sync ---

func (a *buildBookApp) viewSettingsWebDAV(c ui.C) {
	theme := c.Theme()
	ui.Scroll(c).Grow(1).FillWidth().Gap(14).Children(func() {
		// Config card
		ui.Column(c).
			FillWidth().
			Pad(16).
			Gap(12).
			Radius(10).
			Background(theme.Card).
			Border(1, theme.Border).
			Children(func() {
				ui.Row(c).FillWidth().Gap(12).Items(ui.Start).Children(func() {
					ui.Column(c).Gap(2).Grow(1).Children(func() {
						ui.Text(c, "WebDAV 多设备云同步").FontSize(14).Bold()
						ui.Text(c, "支持坚果云、Nextcloud、Alist、群晖 NAS 等标准 WebDAV 网盘。拉取前自动本地备份，上传前校验哈希防止覆盖其他设备新数据。").FontSize(11).Muted()
					})
					ui.Row(c).Gap(6).Items(ui.Center).Children(func() {
						ui.Text(c, "快捷模板：").FontSize(11).Muted()
						if ui.Button(c, "坚果云").Outline().Clicked() {
							a.webdavFormEndpoint = "https://dav.jianguoyun.com/dav/"
							if strings.TrimSpace(a.webdavFormRemoteDir) == "" {
								a.webdavFormRemoteDir = "BuildBook"
							}
							a.webdavPresetHint = "坚果云请在「安全选项 → 第三方应用管理」中生成专用应用密码，勿填登录密码。"
						}
						if ui.Button(c, "Nextcloud").Outline().Clicked() {
							a.webdavFormEndpoint = "https://your-nextcloud-domain/remote.php/dav/files/用户名/"
							if strings.TrimSpace(a.webdavFormRemoteDir) == "" {
								a.webdavFormRemoteDir = "BuildBook"
							}
							a.webdavPresetHint = "Nextcloud / OwnCloud 请在 URL 末尾保留 /remote.php/dav/files/你的用户名/。"
						}
						if ui.Button(c, "Alist / NAS").Outline().Clicked() {
							a.webdavFormEndpoint = "http://127.0.0.1:5244/dav/"
							if strings.TrimSpace(a.webdavFormRemoteDir) == "" {
								a.webdavFormRemoteDir = "BuildBook"
							}
							a.webdavPresetHint = "Alist / 群晖 NAS 请开启 WebDAV 服务并填写对应 /dav 地址与有写入权限的目录。"
						}
					})
				})

				if a.webdavPresetHint != "" {
					ui.Row(c).FillWidth().Pad(10).Radius(8).Background(theme.Selection).Border(1, theme.Border).Children(func() {
						ui.Wrap(c, a.webdavPresetHint).FontSize(11).Color(theme.Primary)
					})
				}

				ui.Row(c).FillWidth().Gap(12).Children(func() {
					ui.Column(c).Grow(1).Gap(4).Children(func() {
						ui.Text(c, "WebDAV 服务器地址 (Endpoint)").FontSize(11).Muted()
						ui.TextField(c, &a.webdavFormEndpoint, "WebDAV 服务器地址", "https://dav.jianguoyun.com/dav/").FillWidth()
					})
					ui.Column(c).Width(200).Gap(4).Children(func() {
						ui.Text(c, "远程目录名").FontSize(11).Muted()
						ui.TextField(c, &a.webdavFormRemoteDir, "远程目录名", "BuildBook").FillWidth()
					})
				})

				ui.Row(c).FillWidth().Gap(12).Children(func() {
					ui.Column(c).Grow(1).Gap(4).Children(func() {
						ui.Text(c, "用户名 / 邮箱").FontSize(11).Muted()
						ui.TextField(c, &a.webdavFormUsername, "用户名", "WebDAV 账号").FillWidth()
					})
					ui.Column(c).Grow(1).Gap(4).Children(func() {
						ui.Text(c, "密码 / 应用专用密码").FontSize(11).Muted()
						ui.Row(c).FillWidth().Gap(6).Items(ui.Center).Children(func() {
							pw := ui.TextField(c, &a.webdavFormPassword, "密码", "推荐使用网盘应用密码").Grow(1)
							if !a.webdavShowPassword {
								pw.Secure()
							}
							toggleLbl := "显示"
							if a.webdavShowPassword {
								toggleLbl = "隐藏"
							}
							if ui.Button(c, toggleLbl).Outline().Clicked() {
								a.webdavShowPassword = !a.webdavShowPassword
							}
						})
					})
				})

				ui.Divider(c).FillWidth()

				ui.Row(c).FillWidth().Gap(12).Items(ui.Center).Children(func() {
					ui.Row(c).Gap(16).Items(ui.Center).Children(func() {
						ui.Checkbox(c, &a.webdavFormEnabled, "启用 WebDAV 云同步（侧边栏显示快捷按钮）")
						ui.Checkbox(c, &a.webdavFormAutoSync, "增删改 / 归档后自动静默上传").Disabled(!a.webdavFormEnabled)
					})
					ui.Spacer(c)

					testLbl := "测试连接"
					if a.webdavTesting {
						testLbl = "测试中..."
					}
					if ui.Button(c, testLbl).Outline().Disabled(a.webdavTesting).Clicked() {
						cfg := a.buildWebDAVFormDTO()
						a.webdavTesting = true
						go func() {
							status, err := a.webdavSvc.TestConnection(cfg)
							a.postUI(func() {
								a.webdavTesting = false
								if err != nil {
									a.toaster.Show("连接测试失败", err.Error(), ui.ToastError)
									return
								}
								a.webdavRemoteStatus = &status
								a.toaster.Show("连接测试成功", status.Message, ui.ToastSuccess)
							})
						}()
					}
					if ui.Button(c, "保存配置").Outline().Clicked() {
						a.saveWebDAVForm(false)
					}
					upLbl := "上传到云端"
					if a.webdavSyncing {
						upLbl = "同步中..."
					}
					if ui.Button(c, upLbl).Disabled(a.webdavSyncing).Clicked() {
						if a.saveWebDAVForm(true) {
							a.webdavUploadAsync(false, false)
						}
					}
					if ui.Button(c, "从云端拉取").Outline().Disabled(a.webdavSyncing).Clicked() {
						if a.saveWebDAVForm(true) {
							a.webdavPullModalOpen = true
						}
					}
				})
			})

		// Sync status card
		ui.Column(c).
			FillWidth().
			Pad(16).
			Gap(12).
			Radius(10).
			Background(theme.Card).
			Border(1, theme.Border).
			Children(func() {
				ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
					ui.Text(c, "云端快照与最近同步状态").FontSize(13).Bold()
					ui.Spacer(c)
					checkLbl := "检查云端快照"
					if a.webdavCheckingRemote {
						checkLbl = "检查中..."
					}
					if ui.Button(c, checkLbl).Outline().Disabled(a.webdavCheckingRemote || strings.TrimSpace(a.webdavFormEndpoint) == "").Clicked() {
						a.webdavCheckingRemote = true
						go func() {
							status, err := a.webdavSvc.GetRemoteStatus()
							a.postUI(func() {
								a.webdavCheckingRemote = false
								if err != nil {
									a.toaster.Show("检查云端快照失败", err.Error(), ui.ToastError)
									return
								}
								a.webdavRemoteStatus = &status
							})
						}()
					}
				})

				ui.Row(c).FillWidth().Gap(12).Children(func() {
					ui.Column(c).Grow(1).Pad(12).Gap(4).Radius(8).Background(theme.Muted).Border(1, theme.Border).Children(func() {
						ui.Text(c, "本机同步记录").FontSize(12).Bold()
						if a.webdavConfig.LastSyncAt != "" {
							action := "从云端拉取"
							if a.webdavConfig.LastSyncAction == "upload" {
								action = "上传至云端"
							}
							ui.Text(c, "时间："+a.webdavConfig.LastSyncAt).FontSize(11).Muted()
							ui.Text(c, "方式："+action).FontSize(11).Muted()
							ui.Text(c, "结果："+a.webdavConfig.LastSyncMessage).FontSize(11).Muted()
						} else {
							ui.Text(c, "尚未执行过云端同步").FontSize(11).Muted()
						}
					})

					ui.Column(c).Grow(1).Pad(12).Gap(4).Radius(8).Background(theme.Muted).Border(1, theme.Border).Children(func() {
						ui.Text(c, "云端快照信息").FontSize(12).Bold()
						if a.webdavRemoteStatus != nil && a.webdavRemoteStatus.RemoteMeta != nil {
							meta := a.webdavRemoteStatus.RemoteMeta
							ui.Textf(c, "来源设备：%s (%s)", meta.Hostname, meta.OS).FontSize(11).Muted()
							ui.Text(c, "更新时间："+meta.UpdatedAt).FontSize(11).Muted()
							ui.Textf(c, "内容统计：%d 单 / %d 归档（%s）", meta.OrderCount, meta.ArchiveCount, formatFileSize(meta.SizeBytes)).FontSize(11).Color(theme.Primary)
						} else if a.webdavRemoteStatus != nil {
							ui.Text(c, a.webdavRemoteStatus.Message).FontSize(11).Muted()
						} else {
							ui.Text(c, "点击右上角「检查云端快照」或「测试连接」可查看云端设备来源与数据量").FontSize(11).Muted()
						}
					})
				})

				ui.Text(c, "安全提示：WebDAV 账号密码仅保存在本机 webdav.json 中，不会上传云端也不会被下拉数据覆盖。").FontSize(11).Muted()
			})
	})
}

func (a *buildBookApp) viewWebDAVConflictModal(c ui.C) {
	theme := c.Theme()
	ui.Modal(c, &a.webdavConflictModalOpen, "检测到云端数据版本冲突", ui.ModalSpec{
		Description: a.webdavConflictMessage,
		Width:       460,
	}, func() {
		if a.webdavConflictMeta != nil {
			m := a.webdavConflictMeta
			ui.Column(c).FillWidth().Pad(12).Gap(4).Radius(8).Background(theme.Muted).Border(1, theme.Border).Children(func() {
				host := m.Hostname
				if host == "" {
					host = "其他设备"
				}
				ui.Textf(c, "云端来源：%s (%s)", host, m.OS).FontSize(12)
				ui.Text(c, "云端时间："+m.UpdatedAt).FontSize(12)
				ui.Textf(c, "云端内容：%d 单 / %d 归档", m.OrderCount, m.ArchiveCount).FontSize(12)
			})
		}
	}, func() {
		if ui.Button(c, "取消").Outline().Clicked() {
			a.webdavConflictModalOpen = false
		}
		if ui.Button(c, "改用从云端拉取").Outline().Disabled(a.webdavSyncing).Clicked() {
			a.webdavDownloadAsync()
		}
		if ui.Button(c, "强制覆盖云端").Destructive().Disabled(a.webdavSyncing).Clicked() {
			a.webdavUploadAsync(true, false)
		}
	})
}

func (a *buildBookApp) viewWebDAVPullModal(c ui.C) {
	ui.Modal(c, &a.webdavPullModalOpen, "确认从 WebDAV 云端拉取数据？", ui.ModalSpec{
		Description: "拉取将用云端最新的 buildbook.db 替换本机数据。系统会在替换前自动为当前本机数据创建一份快照保存在 backups/ 目录，您的 WebDAV 账号配置不会被覆盖。",
		Width:       460,
	}, nil, func() {
		if ui.Button(c, "取消").Outline().Clicked() {
			a.webdavPullModalOpen = false
		}
		if ui.Button(c, "确认拉取并恢复").Disabled(a.webdavSyncing).Clicked() {
			a.webdavDownloadAsync()
		}
	})
}

// --- Sub-tab 3: Local Backup & Restore ---

func (a *buildBookApp) viewSettingsBackup(c ui.C) {
	theme := c.Theme()
	ui.Column(c).
		Grow(1).
		FillWidth().
		Pad(16).
		Gap(14).
		Radius(10).
		Background(theme.Card).
		Border(1, theme.Border).
		Children(func() {
			ui.Row(c).FillWidth().Gap(12).Items(ui.Center).Children(func() {
				ui.Column(c).Gap(2).Grow(1).Children(func() {
					ui.Text(c, "本地数据库与备份恢复（SQLite 单文件）").FontSize(14).Bold()
					ui.Text(c, "数据目录："+a.dataDir).FontSize(11).Muted().Mono()
				})
				ui.Row(c).Gap(8).Items(ui.Center).Children(func() {
					if ui.Button(c, "打开数据目录").Outline().Clicked() {
						if err := openDirInOS(a.dataDir); err != nil {
							a.toaster.Show("打开目录失败", err.Error(), ui.ToastError)
						}
					}
					if ui.Button(c, "备份数据库 (.db)").Outline().Clicked() {
						defaultName := fmt.Sprintf("buildbook-backup-%s.db", time.Now().Format("20060102-150405"))
						savePath, err := app.SaveFile(app.SaveFileOptions{
							Title:            "备份数据库文件",
							SuggestedName:    defaultName,
							DefaultExtension: "db",
							Filters: []app.FileFilter{
								{Name: "SQLite 数据库 (*.db)", Pattern: "*.db"},
							},
						})
						if err != nil {
							if !errors.Is(err, app.ErrCanceled) {
								a.toaster.Show("打开保存对话框失败", err.Error(), ui.ToastError)
							}
						} else if strings.TrimSpace(savePath) != "" {
							if !strings.HasSuffix(strings.ToLower(savePath), ".db") {
								savePath += ".db"
							}
							if err := a.store.BackupTo(savePath); err != nil {
								a.toaster.Show("数据库备份失败", err.Error(), ui.ToastError)
							} else {
								a.toaster.Show("数据库备份成功", savePath, ui.ToastSuccess)
							}
						}
					}
					if ui.Button(c, "从备份恢复").DestructiveOutline().Clicked() {
						a.restoreConfirmOpen = true
					}
				})
			})

			ui.Divider(c).FillWidth()

			ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
				ui.Text(c, "归档前自动快照（默认保留最近 15 份）").FontSize(12).Bold()
				ui.Spacer(c)
				if bkIdx := a.backupsTable.Selected(); bkIdx >= 0 && bkIdx < len(a.autoBackups) {
					if ui.Button(c, "恢复此快照").Outline().Clicked() {
						a.pendingAutoRestoreBk = a.autoBackups[bkIdx]
						a.autoRestoreModalOpen = true
					}
				}
				if ui.Button(c, "刷新列表").Ghost().Clicked() {
					a.refreshAutoBackups()
				}
				if ui.Button(c, "打开备份目录").Outline().Clicked() {
					dir := a.store.BackupsDir()
					if err := openDirInOS(dir); err != nil {
						a.toaster.Show("打开备份目录失败", err.Error(), ui.ToastError)
					}
				}
			})

			if len(a.autoBackups) == 0 {
				ui.Column(c).FillWidth().Pad(16).Radius(8).Background(theme.Muted).Border(1, theme.Border).Children(func() {
					ui.Text(c, "暂无自动备份快照（每次执行「归档」或「Excel 导入」前会自动生成一份一致性数据库备份）").FontSize(12).Muted()
				})
			} else {
				bkVBar := ui.ID(c)
				bkHBar := ui.ID(c)
				ui.Table(c, &a.backupsTable, ui.TableSpec{
					Source: &a.backupsSource,
					Columns: []ui.TableColumn{
						{Title: "快照文件名"},
						{Title: "大小", Width: 100, Alignment: style.TableAlignRight},
						{Title: "修改时间", Width: 180},
					},
					Striped:                  true,
					RowHeight:                36,
					FontSize:                 12,
					Scrollbar:                bkVBar,
					HorizontalScrollbar:      bkHBar,
					ScrollbarLabel:           "快照纵向滚动条",
					HorizontalScrollbarLabel: "快照横向滚动条",
					ScrollbarSize:            10,
					ScrollbarGutter:          14,
				}).Grow(1).FillWidth()
			}
		})
}

func (a *buildBookApp) viewRestoreConfirmModal(c ui.C) {
	ui.Modal(c, &a.restoreConfirmOpen, "确认从备份恢复数据库？", ui.ModalSpec{
		Description: "恢复操作将用选定的备份文件覆盖当前所有装机记录、历史归档、模板和词库。建议在恢复前先点击「备份数据库」留存当前数据。",
		Width:       460,
	}, nil, func() {
		if ui.Button(c, "取消").Outline().Clicked() {
			a.restoreConfirmOpen = false
		}
		if ui.Button(c, "选择备份文件并恢复").Destructive().Clicked() {
			a.restoreConfirmOpen = false
			paths, err := app.OpenFiles(app.OpenFileOptions{
				Title: "选择要恢复的数据库备份文件",
				Filters: []app.FileFilter{
					{Name: "SQLite 数据库 (*.db)", Pattern: "*.db"},
				},
			})
			if err != nil {
				if !errors.Is(err, app.ErrCanceled) {
					a.toaster.Show("打开文件选择框失败", err.Error(), ui.ToastError)
				}
				return
			}
			if len(paths) == 0 || strings.TrimSpace(paths[0]) == "" {
				return
			}
			if err := a.store.RestoreFrom(paths[0]); err != nil {
				a.toaster.Show("恢复数据库失败", err.Error(), ui.ToastError)
				return
			}
			_ = a.reloadAll()
			a.scheduleWebDAVAutoUpload()
			a.toaster.Show("数据库恢复成功", "已重新加载全部数据", ui.ToastSuccess)
		}
	})
}

func (a *buildBookApp) viewAutoRestoreModal(c ui.C) {
	msg := fmt.Sprintf("将使用快照 %s（%s）覆盖当前数据库，当前所有装机单、历史归档和词库将回到该快照时刻。",
		a.pendingAutoRestoreBk.Name, a.pendingAutoRestoreBk.ModTime)
	ui.Modal(c, &a.autoRestoreModalOpen, "确认恢复自动备份快照？", ui.ModalSpec{
		Description: msg,
		Width:       460,
	}, nil, func() {
		if ui.Button(c, "取消").Outline().Clicked() {
			a.autoRestoreModalOpen = false
		}
		if ui.Button(c, "确认恢复此快照").Destructive().Clicked() {
			bk := a.pendingAutoRestoreBk
			a.autoRestoreModalOpen = false
			cleanTarget := filepath.Clean(bk.Path)
			cleanDir := filepath.Clean(a.store.BackupsDir())
			rel, err := filepath.Rel(cleanDir, cleanTarget)
			if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
				a.toaster.Show("恢复失败", "只能从自动备份目录恢复快照文件", ui.ToastError)
				return
			}
			if err := a.store.RestoreFrom(cleanTarget); err != nil {
				a.toaster.Show("恢复快照失败", err.Error(), ui.ToastError)
				return
			}
			_ = a.reloadAll()
			a.scheduleWebDAVAutoUpload()
			a.toaster.Show("已从快照恢复数据库", bk.Name, ui.ToastSuccess)
		}
	})
}
