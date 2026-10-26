# RegisterRegionInfo

用于给对接系统注册region信息的接口。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/system/v1/region/register`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS RegisterRegionInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS RegisterRegionInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS RegisterRegionInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
