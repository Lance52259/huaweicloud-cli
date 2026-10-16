# ShowKernelUpgradeCheckResult

查询实例升级预检查结果。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/database-version/upgrade/pre-check-result`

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
hcloud GaussDB ShowKernelUpgradeCheckResult --cli-profile=profileName --project_id=value --databases_instance_infos.[N].current_version=value --databases_instance_infos.[N].instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  upgrade_precheck_result
    string    **参数解释**：
    
    预检查结果。
    
    **取值范围**：
    
    - true：成功。
    - false：失败。
  updated_at
    integer    **参数解释**：
    
    预检查完成时间。
    
    **取值范围**：
    
    格式为UNIX时间戳，单位是毫秒，时区为UTC标准时区。
  upgrade_precheck_detail.[N].check_item
    string    **参数解释**：
    
    升级预检查项目。
    
    **取值范围**：
    
    - Upgrade permission check：升级权限检查。
    - Instance version check：实例源版本检查。
    - Resource check：资源检查。
    - Upgrade feature compatibility check：升级特性兼容性检查。
  upgrade_precheck_detail.[N].check_description
    string    **参数解释**：
    
    升级预检查项说明。
    
    **取值范围**：
    
    不涉及。
  upgrade_precheck_detail.[N].check_object
    string    **参数解释**：
    
    升级预检查对象。
    
    **取值范围**：
    
    不涉及。
  upgrade_precheck_detail.[N].check_status
    string    **参数解释**：
    
    升级预检查项的检查状态。
    
    **取值范围**：
    
    - passed：检查通过。
    - failed：检查失败。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "updated_at": 1775802349268,
  "upgrade_precheck_detail": [
    {
      "check_description": "The operation not supported. Contact the administrator please.",
      "check_item": "Upgrade permission check",
      "check_object": "user permission",
      "check_status": "failed"
    }
  ],
  "upgrade_precheck_result": "false"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
