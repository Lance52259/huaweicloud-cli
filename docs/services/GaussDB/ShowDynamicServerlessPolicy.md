# ShowDynamicServerlessPolicy

查询实例的动态Serverless算力策略。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/serverless/dynamic-policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    
    **默认值**：
    
    en-us
  --instance_id
    required    string    path    **参数解释**：
    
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
hcloud GaussDB ShowDynamicServerlessPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  available_vcpus
    array    **参数解释**：
    
    可选动态Serverless算力列表，不支持动态Serverless的实例该列表为空。
    
    **取值范围**：
    
    不涉及。
  current_vcpus
    string    **参数解释**：
    
    当前动态Serverless算力。
    
    **取值范围**：
    
    available_vcpus中的可选算力，大于等于min_vcpus，并且小于等于max_vcpus。未开启动态Serverless时为null。
  max_vcpus
    string    **参数解释**：
    
    最大动态Serverless算力。
    
    **取值范围**：
    
    available_vcpus中的可选算力，并且大于等于min_vcpus。未开启动态Serverless时为null。
  min_vcpus
    string    **参数解释**：
    
    最小动态Serverless算力。
    
    **取值范围**：
    
    available_vcpus中的可选算力，并且小于等于max_vcpus。未开启动态Serverless时为null。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "available_vcpus": [
    8
  ],
  "current_vcpus": 4,
  "max_vcpus": 32,
  "min_vcpus": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
