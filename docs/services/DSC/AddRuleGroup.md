# AddRuleGroup

根据指定的规则组名称和扫描规则列表创建敏感数据扫描规则组

- 云服务：DSC（DSC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sdg/server/scan/groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category
    optional    string    body    规则类别，内置规则(BUILT_IN)或自建规则(BUILT_SELF)
  --default_status
    optional    boolean    body    是否默认规则组
  --group_desc
    optional    string    body    规则组描述
  --group_name
    optional    string    body    规则组名称
  --id
    optional    string    body    规则组ID
  --rule_ids.[N]
    optional    array<string>    body    包含的规则ID列表
```

## 请求示例

1. 执行 `hcloud DSC AddRuleGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSC AddRuleGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "category": "value",
    "default_status": true,
    "group_desc": "value",
    "group_name": "value",
    "id": "value",
    "rule_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DSC AddRuleGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  msg
    string    返回消息
  status
    string    返回状态，如'200','400'
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "msg": "xxxx",
  "status": "RESPONSE_SUCCESS"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
