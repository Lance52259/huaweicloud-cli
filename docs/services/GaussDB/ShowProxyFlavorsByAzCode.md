# ShowProxyFlavorsByAzCode

根据azCode查询数据库代理规格信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/proxy/flavors`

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
    
    **默认取值**：
    
    en-us。
  --az_codes
    required    string    query    **参数解释**：
    
    可用区。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --proxy_engine_name
    required    string    query    **参数解释**：
    
    代理引擎名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    taurusproxy。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

```bash
hcloud GaussDB ShowProxyFlavorsByAzCode --cli-profile=profileName --project_id=value --az_codes=value --proxy_engine_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "proxy_flavor_groups": [
    {
      "group_type": "x86",
      "proxy_flavors": [
        {
          "az_status": {
            "cn-north-7c": "normal"
          },
          "db_type": "Proxy",
          "id": "2058dfba-58aa-4869-833b-8a0717c7d06f",
          "ram": "4",
          "spec_code": "gaussdb.proxy.large.x86.2",
          "supported_ipv6": false,
          "vcpus": "2"
        },
        {
          "az_status": {
            "cn-north-7c": "normal"
          },
          "db_type": "Proxy",
          "id": "ad903fda-ee54-4ad6-87e6-23000c21de78",
          "ram": "8",
          "spec_code": "gaussdb.proxy.xlarge.x86.2",
          "supported_ipv6": false,
          "vcpus": "4"
        }
      ]
    }
  ]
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
