# UpdatePolicy

修改防护策略：修改防护策略内容，包含策略名称、相关规则开启状态、防护动作以及检测规则配置，同时给使用该策略的服务器下发新的策略。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/rasp/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    query    策略ID
  --policy_name
    required    string    query    策略名称
  --enterprise_project_id
    optional    string    query    企业项目ID，查询所有企业项目时填写：all_granted_eps
  --feature_list.[N].chk_feature_id
    required    integer    body    检测特性规则ID
  --feature_list.[N].enabled
    required    integer    body    开启状态 0 关闭 1 开启
  --feature_list.[N].feature_configure
    required    string    body    检测特性规则配置信息
  --feature_list.[N].protective_action
    required    integer    body    防护动作 1 检测  2 检测并阻断/拦截
```

## 请求示例

1. 执行 `hcloud HSS UpdatePolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS UpdatePolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "feature_list": [
      {
        "chk_feature_id": 1,
        "enabled": 1,
        "feature_configure": "value",
        "protective_action": 1
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "policy_id": "value",
    "policy_name": "value"
  }
}
```

```bash
hcloud HSS UpdatePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
