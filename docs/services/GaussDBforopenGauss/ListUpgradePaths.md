# ListUpgradePaths

查询引擎的升级路径

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/upgrade-paths`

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
  --source_version
    required    string    query    **参数解释**:
    源引擎版本号。
    **约束限制**:
    不涉及
    **取值范围**:
    不涉及
    **默认取值**:
    不涉及。
  --target_version
    optional    string    query    **参数解释**:
    目标引擎版本号。
    **约束限制**:
    不涉及
    **取值范围**:
    不涉及
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ListUpgradePaths --cli-profile=profileName --project_id=value --source_version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  version_infos.[N].version
    string    **参数解释**:
    引擎版本号。
    **取值范围**:
    不涉及
  version_infos.[N].kernel_version
    string    **参数解释**:
    内核引擎版本号。
    **取值范围**:
    不涉及
  version_infos.[N].recommend
    boolean    **参数解释**:
    是否为推荐版本。
    **取值范围**:
    - true：推荐版本
    - flase: 非推荐版本
  version_edges.[N].start_version
    string    **参数解释**:
    源引擎版本号。
    **取值范围**:
    不涉及
  version_edges.[N].end_version
    string    **参数解释**:
    目标引擎版本号。
    **取值范围**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "version_edges": [
    {
      "end": "8.220.0",
      "start": "3.226.0"
    }
  ],
  "version_infos": [
    {
      "kernel_version": "1",
      "recommended": true,
      "version": "3.226.0"
    },
    {
      "kernel_version": "1",
      "recommend": true,
      "version": "8.220.0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
