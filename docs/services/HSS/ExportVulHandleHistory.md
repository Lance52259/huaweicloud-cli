# ExportVulHandleHistory

创建漏洞处置历史记录的导出任务。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/vulnerability/handle-history/export-task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --export_header_list.[N].[N]
    required    array<string>    body    表头信息，列表包含两个元素：第一个元素为该列数据的key，第二个元素为该列的表头名称；合法的key值及其对应的表头（表头名称可自定义）：
      - vul_type：漏洞类型
      - vul_name：漏洞名称
      - vul_id：漏洞ID
      - cve_info：漏洞的cve信息
      - host_name：服务器名称
      - host_id：服务器ID
      - intranet_ip：服务器IP
      - description：备注
      - user_name：处置人用户名
      - handle_time：处置时间
      - handle_type：处置动作
      - status：漏洞状态
      - failed_reason：处置失败原因
      - app_name：软件名称
      - app_version：软件版本
      - app_path：软件路径
  --asset_value
    optional    string    body    资产重要性，包含如下3种
    important ：重要资产
    common ：一般资产
    test ：测试资产
  --export_size
    optional    integer    body    导出数据条数
  --group_name
    optional    string    body    服务器组
  --host_ip
    optional    string    body    服务器ip
  --host_name
    optional    string    body    服务器名称
  --status
    optional    string    body    漏洞状态
    vul_status_unfix : 未处理
    vul_status_ignored : 已忽略
    vul_status_verified : 验证中
    vul_status_fixing : 修复中
    vul_status_fixed : 修复成功
    vul_status_reboot : 修复成功待重启
    vul_status_failed : 修复失败
    vul_status_fix_after_reboot : 请重启主机再次修复
  --vul_id
    optional    string    body    漏洞ID
  --vul_type
    optional    string    body    漏洞类型，包含如下：
      -linux_vul : linux漏洞
      -windows_vul : windows漏洞
      -web_cms : Web-CMS漏洞
      -app_vul : 应用漏洞
      -urgent_vul : 应急漏洞
```

## 请求示例

1. 执行 `hcloud HSS ExportVulHandleHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ExportVulHandleHistory --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "asset_value": "value",
    "export_header_list": [
      {}
    ],
    "export_size": 1,
    "group_name": "value",
    "host_ip": "value",
    "host_name": "value",
    "status": "value",
    "vul_id": "value",
    "vul_type": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS ExportVulHandleHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    导出任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "xxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
