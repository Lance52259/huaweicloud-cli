# RegisterRegionInfo

用于给对接系统注册region信息的接口。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/system/v1/region/register`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --isAddResourcePool
    optional    boolean    query    是否添加资源池的标志
  --globalId
    required    string    body    region的运营侧Id。
  --locales
    required    string    body    地域名称的国际化
  --name
    required    string    body    地域名称
  --nativeId
    required    string    body    地域的id
  --type
    required    string    body    地域的类型
  --cloudPlatformType
    optional    string    body    云平台类型
  --manufacturer
    optional    string    body    厂商
  --remark
    optional    string    body    描述
  --status
    optional    string    body    地域的状态
  --version
    optional    string    body    版本
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS RegisterRegionInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS RegisterRegionInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloudPlatformType": "value",
    "globalId": "value",
    "locales": "value",
    "manufacturer": "value",
    "name": "value",
    "nativeId": "value",
    "remark": "value",
    "status": "value",
    "type": "value",
    "version": "value"
  },
  "query": {
    "isAddResourcePool": true
  }
}
```

```bash
hcloud ManageOneOCHCS RegisterRegionInfo --cli-profile=profileName --cli-jsonInput=request.json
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
