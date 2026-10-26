# ListTagAssociatedRes

查询标签关联的资源。


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/cmdbtag/v1/resources/tags`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --pageNo
    required    integer    query    分页。
  --pageSize
    required    integer    query    分页大小。
  --tagId
    required    string    query    标签的id。
  --logicalRegionIds
    optional    string    query    逻辑位置id。
  --resourceType
    optional    string    query    资源类型。租户资源使用全小写，以下系统资源使用全小写，SYS_PhysicalHost、SYS_VM、SYS_BusinessRegion、SYS_ResourcePool、SYS_Azone、SYS_Cluster、SYS_Volume、SYS_Flavor、 SYS_Image。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS ListTagAssociatedRes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListTagAssociatedRes --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "logicalRegionIds": "value",
    "pageNo": 1,
    "pageSize": 1,
    "resourceType": "value",
    "tagId": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS ListTagAssociatedRes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datas": [
    {
      "mouiUrl": "/mouiwebsite/moui.html?resType=SYS_HighdensityServer\u0026resId=7222EA805A7F39968F7AC84EB20D9EEE",
      "name": "XXX",
      "resId": "7222EA805A7F39968F7AC84EB20D9EEE",
      "resType": "SYS_HighdensityServer"
    }
  ],
  "errorMsg": null,
  "pageNo": 1,
  "pageSize": 10,
  "resourceTypes": {
    "current": "SYS_HighdensityServer",
    "datas": [
      {
        "i18n": {
          "en_US": {
            "id": "ID",
            "name": "Name"
          },
          "resourceType_en_US": "High-Density Server",
          "resourceType_zh_CN": "XXX",
          "zh_CN": {
            "id": "ID",
            "name": "mingcheng"
          }
        },
        "isSupportJump": true,
        "resourceType": "SYS_HighdensityServer"
      }
    ]
  },
  "retCode": "00000000",
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
