# ExportVuls

导出漏洞及漏洞影响的主机的相关信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/vul/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category
    required    string    query    导出漏洞数据类别:
      - vul ：漏洞
      - host: 主机漏洞
  --export_size
    required    integer    query    导出数据条数
  --asset_value
    optional    string    query    资产重要性
    important
    common
    test
  --cve_id
    optional    string    query    漏洞编号
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --group_name
    optional    string    query    服务器组名称
  --handle_status
    optional    string    query    处置状态，包含如下:
      - unhandled ：未处理
      - handled : 已处理
  --host_id
    optional    string    query    主机id，导出单台主机漏洞时会用到
  --label_list
    optional    string    query    漏洞标签
  --limit
    optional    integer    query    limit
  --node_type
    optional    string    query    **参数解释**:
    节点类型
    **约束限制**:
    不涉及
    **取值范围**:
    - cce：cce节点
    - not_cce：非cce节点
    字符长度0-256位
    **默认取值**:
    不涉及
  --offset
    optional    integer    query    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
  --repair_priority
    optional    string    query    修复优先级
    Critical：紧急
    High：高
    Medium：中
    Low：低
  --status
    optional    string    query    漏洞状态，包含如下：
      - vul_status_unfix：未处理
      - vul_status_ignored：已忽略
      - vul_status_verified：验证中
      - vul_status_fixing：修复中
      - vul_status_fixed：修复成功
      - vul_status_reboot：修复成功待重启
      - vul_status_failed：修复失败
      - vul_status_fix_after_reboot：请重启主机再次修复
  --type
    optional    string    query    漏洞类型，包含如下：
      -linux_vul : linux漏洞
      -windows_vul : windows漏洞
      -web_cms : Web-CMS漏洞
      -app_vul : 应用漏洞
      -urgent_vul : 应急漏洞
  --vul_id
    optional    string    query    漏洞ID
  --vul_name
    optional    string    query    漏洞名称
  --export_headers.[N].[N]
    required    array<string>    body    表头信息，列表包含两个元素：第一个元素为该列数据的key，第二个元素为该列的表头名称
  --host_id_list.[N]
    optional    array<string>    body    指定导出的主机id列表
  --vul_id_list.[N]
    optional    array<string>    body    指定导出的漏洞id列表
```

## 请求示例

1. 执行 `hcloud HSS ExportVuls --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ExportVuls --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "export_headers": [
      {}
    ],
    "host_id_list": [
      {}
    ],
    "vul_id_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_value": "value",
    "category": "value",
    "cve_id": "value",
    "enterprise_project_id": "value",
    "export_size": 1,
    "group_name": "value",
    "handle_status": "value",
    "host_id": "value",
    "label_list": "value",
    "limit": 1,
    "node_type": "value",
    "offset": 1,
    "repair_priority": "value",
    "status": "value",
    "type": "value",
    "vul_id": "value",
    "vul_name": "value"
  }
}
```

```bash
hcloud HSS ExportVuls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
