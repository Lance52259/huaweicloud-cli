# ListWebTamperProtectionDirectory

查询防护配置关联的容器的防护目录列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/webtamper/protection-directories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --protection_config_id
    required    string    query    **参数解释**:
    防护配置id
    **约束限制**:
    不涉及。
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --type
    required    string    query    **参数解释**:
    网页防篡改类型
    **约束限制**:
    不涉及。
    **取值范围**:
    - container_wtp：容器网页防篡改
    **默认取值**:
    不涉及
  --container_id
    optional    string    query    **参数解释**:
    受影响容器id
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
  --protect_directory
    optional    string    query    **参数解释**:
    防护目录
    **约束限制**:
    不涉及。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --status
    optional    string    query    **参数解释**:
    防护状态
    **约束限制**:
    type为container_wtp时必传
    **取值范围**:
    - protected：防护中
    - protect_failed：防护失败
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListWebTamperProtectionDirectory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListWebTamperProtectionDirectory --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "container_id": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "protect_directory": "value",
    "protection_config_id": "value",
    "status": "value",
    "type": "value"
  }
}
```

```bash
hcloud HSS ListWebTamperProtectionDirectory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    防护配置关联的容器的防护目录总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].protect_directory
    string    **参数解释**：
    集群ID
    **取值范围**：
    字符长度1-256位
  data_list.[N].status
    string    **参数解释**:
    防护状态
    **取值范围**:
    - protected：防护中
    - protect_failed：防护失败
  data_list.[N].failed_reason
    string    **参数解释**：
    防护失败原因
    **取值范围**：
    字符长度1-256位
  data_list.[N].backup_directory
    string    **参数解释**：
    本地备份路径
    **取值范围**：
    字符长度1-256位
  data_list.[N].exclude_child_directory_list.[N]
    array<string>    **参数解释**：
    需要排除的子目录
    **取值范围**：
    字符长度1-256位
  data_list.[N].exclude_file_list.[N]
    array<string>    **参数解释**：
    需要排除的子文件
    **取值范围**：
    字符长度1-256位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "backup_directory": "/var/temp/wtp_backup",
      "exclude_child_directory_list": [
        "/root/www/log"
      ],
      "exclude_file_list": [
        "/var/temp/wtp_backup"
      ],
      "failed_reason": "none",
      "protect_directory": "/root/www",
      "status": "protected"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
