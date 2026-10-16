# AddCicdConfiguration

新增cicd配置。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/image/cicd/configurations`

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
  --cicd_name
    required    string    body    **参数解释**
    cicd配置信息
    **约束限制**
    不涉及
    **取值范围**
    字符长度1-128位
    **默认取值**
    不涉及
  --image_whitelist.[N]
    optional    array<string>    body    **参数解释**
    镜像白名单
    **约束限制**
    不涉及
    **取值范围**
    最小值0，最大值1000
    **默认取值**
    不涉及
  --vulnerability_blocklist.[N]
    optional    array<string>    body    **参数解释**
    漏洞黑名单
    **约束限制**
    不涉及
    **取值范围**
    最小值0，最大值1000
    **默认取值**
    不涉及
  --vulnerability_whitelist.[N]
    optional    array<string>    body    **参数解释**
    漏洞白名单
    **约束限制**
    不涉及
    **取值范围**
    最小值0，最大值1000
    **默认取值**
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS AddCicdConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS AddCicdConfiguration --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cicd_name": "value",
    "image_whitelist": [
      {}
    ],
    "vulnerability_blocklist": [
      {}
    ],
    "vulnerability_whitelist": [
      {}
    ]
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
hcloud HSS AddCicdConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cicd_id
    string    **参数解释**：
    cicd标识
    **取值范围**：
    字符长度1-128位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cicd_id": "xxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
