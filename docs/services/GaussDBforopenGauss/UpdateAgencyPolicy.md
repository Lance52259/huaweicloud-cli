# UpdateAgencyPolicy

更新委托权限策略

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/agency/{{agency_name}}/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --agency_name
    required    string    path    **参数解释**:
    委托名称
    **约束限制**:
    不涉及。
    **取值范围**:
    RDSAccessProjectResource
    **默认取值**:
    RDSAccessProjectResource
  --bind_role_names.[N]
    required    array<string>    body    **参数解释**:
    委托绑定的权限策略集合。
    **约束限制**:
    不涉及。
  --unbind_role_names.[N]
    required    array<string>    body    **参数解释**:
    委托解绑的权限策略集合。
    **约束限制**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss UpdateAgencyPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss UpdateAgencyPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bind_role_names": [
      {}
    ],
    "unbind_role_names": [
      {}
    ]
  },
  "path": {
    "agency_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss UpdateAgencyPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
