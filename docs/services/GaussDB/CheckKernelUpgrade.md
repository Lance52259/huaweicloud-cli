# CheckKernelUpgrade

实例升级预检查。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/database-version/upgrade/pre-check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us：英文。
    - zh-cn：中文。
    
    **默认取值**：
    
    en-us。
  --databases_instance_infos.[N].current_version
    required    string    body    **参数解释**：
    
    实例当前的内核版本。可通过调用[查询内核版本信息](https://support.huaweicloud.com/api-taurusdb/ShowInstanceDatabaseVersion.html)接口获取。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --databases_instance_infos.[N].instance_id
    required    string    body    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

```bash
hcloud GaussDB CheckKernelUpgrade --cli-profile=profileName --project_id=value --databases_instance_infos.[N].current_version=value --databases_instance_infos.[N].instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_ids.[N]
    array<string>    **参数解释**：
    
    预检查任务ID集合。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_ids": [
    "12edd063-bce6-4780-88c1-aadd094046e8",
    "12edd063-bce6-4780-88c1-abdd094046e8"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
