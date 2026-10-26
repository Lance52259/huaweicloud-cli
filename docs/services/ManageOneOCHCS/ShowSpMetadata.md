# ShowSpMetadata

查询元数据。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET "https://{endpoint}/mounisso/v1/sp/metadata/{idpId}"
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /mounisso/v1/sp/metadata/{{idpId}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --idpId
    required    string    path    IDP名称。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowSpMetadata --cli-profile=profileName --idpId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
