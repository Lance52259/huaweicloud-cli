# ListProductJoinSystem

查询对接系统基本信息。(仅限于NFVO场景使用)

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/ies/systemaccessservice/v1/openapi/instance`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --product
    required    string    query    产品名。
  --hostname
    optional    string    query    系统IP地址。
  --isGetPage
    optional    string    query    是否获取页。
  --name
    optional    string    query    系统名。
  --pageNo
    optional    integer    query    页数。
  --pageSize
    optional    integer    query    页大小。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS ListProductJoinSystem --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListProductJoinSystem --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "hostname": "value",
    "isGetPage": "value",
    "name": "value",
    "pageNo": 1,
    "pageSize": 1,
    "product": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS ListProductJoinSystem --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "createTime": "2016-12-01 03:04:55",
    "hostName": "*.*.*.*",
    "lastModifyTime": "2016-12-01 03:03:50",
    "name": "zhangsan",
    "nativeId": "*.*.*.*",
    "product": "controller",
    "productName": "ACCampus",
    "protocol": "REST",
    "regionId": "1",
    "systemId": "7780997496678239816",
    "vendor": "HUAWEI",
    "version": "V300R001C10"
  }
]
```

## 常见错误码

该云服务暂无内置错误码数据。
