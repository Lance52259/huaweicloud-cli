# SaveBrowsingHistory

保存用户访问记录。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/browsing-history`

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
  --action
    required    string    body    用户页面访问动作in:进入页面，out:离开页面
  --path
    required    string    body    路径
  --id
    optional    string    body    访问记录id,仅当type为out时携带
```

## 请求示例

1. 执行 `hcloud HSS SaveBrowsingHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS SaveBrowsingHistory --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "id": "value",
    "path": "value"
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
hcloud HSS SaveBrowsingHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    uuid，仅当请求type为in时返回
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "855dd9e1-d1a0-4aa7-8c02-1c11428711d2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
