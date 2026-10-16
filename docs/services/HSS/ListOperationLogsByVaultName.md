# ListOperationLogsByVaultName

查询备份恢复任务列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/ransomware/backup/operation-logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页显示个数
  --offset
    required    integer    query    查询起始点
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
  --last_days
    optional    integer    query    查询时间范围
  --resource_name
    optional    string    query    服务器名称
  --status
    optional    string    query    恢复状态，包含如下：
      - success : 成功
      - skipped : 跳过
      - failed : 失败
      - running : 正在运行
      - timeout : 超时
      - waiting : 等待
```

## 请求示例

1. 执行 `hcloud HSS ListOperationLogsByVaultName --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListOperationLogsByVaultName --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "last_days": 1,
    "limit": 1,
    "offset": 1,
    "resource_name": "value",
    "status": "value"
  }
}
```

```bash
hcloud HSS ListOperationLogsByVaultName --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  data_list.[N].host_id
    string    主机ID
  data_list.[N].host_name
    string    主机名称
  data_list.[N].backup_name
    string    备份名称
  data_list.[N].process
    integer    恢复进度（百分比）
  data_list.[N].status
    string    恢复状态，包含如下：
      - success : 成功
      - skipped : 跳过
      - failed : 失败
      - running : 正在运行
      - timeout : 超时
      - waiting : 等待
  data_list.[N].started_at
    string    任务开始时间
  data_list.[N].ended_at
    string    任务结束时间
  data_list.[N].error_info.code
    string    错误码
  data_list.[N].error_info.message
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "backup_name": "autobk_9",
      "ended_at": "2025-03-06T05:26:18Z",
      "error_info": {
        "code": "",
        "message": ""
      },
      "host_id": "c882e0-c4c1-4e89-b99a-f632",
      "host_name": "ecs-test",
      "process": 100,
      "started_at": "2025-03-06T05:26:18Z",
      "status": "success"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
