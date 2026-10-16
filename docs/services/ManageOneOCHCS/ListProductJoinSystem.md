# ListProductJoinSystem

查询对接系统基本信息。(仅限于NFVO场景使用)

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/ies/systemaccessservice/v1/openapi/instance`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ManageOneOCHCS ListProductJoinSystem --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListProductJoinSystem --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneOCHCS ListProductJoinSystem --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
