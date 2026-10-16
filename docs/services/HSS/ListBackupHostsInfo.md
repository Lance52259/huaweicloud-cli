# ListBackupHostsInfo

查询远端备份服务器列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/wtp/backup-hosts`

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
  --is_run
    optional    boolean    query    **参数解释**:
    是否仅显示Agent在线的远端备份服务器
    **约束限制**:
    不涉及
    **取值范围**:
    - true ：仅显示Agent状态为在线的远端备份服务器。
    - false：显示全部Agent状态的远端备份服务器。
    
    **默认取值**:
    false
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
```

## 请求示例

1. 执行 `hcloud HSS ListBackupHostsInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListBackupHostsInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "is_run": true,
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ListBackupHostsInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].backup_host_ip
    string    **参数解释**:
    备份服务器IP
    **取值范围**:
    字符长度0-256位
  data_list.[N].backup_host_port
    integer    **参数解释**:
    备份服务器端口
    **取值范围**:
    最小值0，最大值65535
  data_list.[N].backup_dir
    string    **参数解释**:
    备份路径
    **取值范围**:
    字符长度0-256位
  data_list.[N].backup_host_status
    integer    **参数解释**:
    备份状态
    **取值范围**:
    - -1 ：启动失败
    - 0 ：未启动
    - 1 ：运行中
    - 2 ：启动中
  data_list.[N].backup_host_name
    string    **参数解释**:
    远端备份服务器的服务器名称
    **取值范围**:
    字符长度0-256位
  data_list.[N].backup_host_id
    string    **参数解释**:
    远端备份服务器的服务器ID
    **取值范围**:
    字符长度0-256位
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "backup_dir": "/back",
      "backup_host_id": "96ae7317-b5c4-4bc8-aa90-eda53f23e99e",
      "backup_host_ip": "192.168.1.1",
      "backup_host_name": "backup_host_name",
      "backup_host_port": 8080,
      "backup_host_status": 1
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
