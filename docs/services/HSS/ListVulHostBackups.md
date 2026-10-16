# ListVulHostBackups

查询可回滚的备份列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/backup/backups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id
    required    string    query    **参数解释**:
    主机ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --vul_id
    required    string    query    **参数解释**:
    漏洞ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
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

1. 执行 `hcloud HSS ListVulHostBackups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListVulHostBackups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "host_id": "value",
    "limit": 1,
    "offset": 1,
    "vul_id": "value"
  }
}
```

```bash
hcloud HSS ListVulHostBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    取值0-10000
  data_list.[N].backup_time
    integer    **参数解释**:
    备份时间（时间戳，单位为毫秒）
    **取值范围**:
    取值0-9223372036854775807
  data_list.[N].backup_id
    string    **参数解释**:
    备份id
    **取值范围**:
    字符长度1-128位
  data_list.[N].backup_name
    string    **参数解释**:
    备份名称
    **取值范围**:
    字符长度1-64位
  data_list.[N].status
    string    **参数解释**:
    备份状态
    **取值范围**:
    - available：可用
    - protecting：备份中
    - deleting：删除中
    - restoring：恢复中
    - error：错误
    - waiting_protect：待备份
    - waiting_delete：待删除
    - waiting_restore：待恢复
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "backup_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
      "backup_name": "hss_fix_vul_backup",
      "backup_time": 11,
      "status": "available"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
