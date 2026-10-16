# RegisterCloudInfraInfo

用于给对接系统注册资源池信息的接口。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/system/v1/resourcepool/register`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --locales
    required    string    body    名称国际化
  --logicalRegionNativeId
    required    string    body    地域的nativeId
  --type
    required    string    body    资源池类型
  --cloudInfraAttrs.[N].attr
    optional    string    body    资源池属性名。
  --cloudInfraAttrs.[N].value
    optional    string    body    资源池属性值。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS RegisterCloudInfraInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS RegisterCloudInfraInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloudInfraAttrs": [
      {
        "attr": "value",
        "value": "value"
      }
    ],
    "locales": "value",
    "logicalRegionNativeId": "value",
    "type": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS RegisterCloudInfraInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "description": "success",
  "language": "en_us"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
