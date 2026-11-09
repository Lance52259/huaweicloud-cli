# ListResourceUnderNode

该接口用于查询绑定在节点上的资源列表。

- 云服务：AOM（AOM）
- 接口版本：v3
- 请求方式：`POST /v1/resource/{{rf_resource_type}}/type/{{type}}/ci-relationships`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --rf_resource_type
    required    string    path    云服务资源,同rms服务的provider
  --type
    required    string    path    云服务资源类型,同rms服务的type
  --ci_type
    required    string    body    节点类型，取值：application、sub_application、component、environment
  --ci_id
    optional    string    body    节点id列表;如果ci_ids和ci_id同时有，则优先ci_ids，但是不能同时为空。但是不支持应用批量查询
  --ci_ids.[N]
    optional    array<string>    body    节点id列表;如果ci_ids和ci_id同时有，则优先ci_ids，但是不能同时为空
  --ci_region
    optional    string    body    环境的region信息，若没有值，代表全部
  --ci_relationships
    optional    boolean    body    是否需要返回拓扑树,默认是false。需要：true---性能差，不需要false--性能好
  --keywords.{*}
    optional    string    body    关键字模糊搜索。Key取值：NAME、RESOURCE_ID
  --limit
    optional    integer    body    查询返回记录的数量限制。limit可以为空，如果值小于1或者大于100，则会使用默认值100
  --marker
    optional    string    body    页面的分页标志位,为分页的最后一条记录的id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AOM ListResourceUnderNode/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM ListResourceUnderNode/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ci_id": "string",
    "ci_ids": [
      {}
    ],
    "ci_region": "string",
    "ci_relationships": true,
    "ci_type": " \"ci_type\": \"environment\"",
    "keywords": {
      "{*}": "value"
    },
    "limit": 0,
    "marker": "string"
  },
  "path": {
    "rf_resource_type": "value",
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AOM ListResourceUnderNode/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N]
    array<object>    分页查询的数据。
  page_info
    object    分页信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "addresses": [
        {
          "host_ip": "117.1.0.1",
          "ip_type": "fixed",
          "ip_version": 4,
          "mac": null
        },
        {
          "host_ip": "179.1.0.1",
          "ip_type": "floating",
          "ip_version": 4,
          "mac": null
        }
      ],
      "agent_state": "UNINSTALLED",
      "cloud_vendors": "His",
      "env_ids": [
        "63c2195e9da846258b113205184b2b53"
      ],
      "id": "7015d303a8454f49a289dd47ada4b60c",
      "resource_id": "aom_7015d303a8454f49a289dd47ada4b60c",
      "resource_name": "luban121000000333",
      "resource_region": "xxx",
      "status": "ACTIVE",
      "topology": [
        {
          "app_id": "07f6836530e24efdab068aacef933d4b",
          "app_name": "test91",
          "component_id": "b218263a62554ad6aa976908e4990cf3",
          "component_name": "组件99",
          "env_id": "63c2195e9da846258b113205184b2b53",
          "env_name": "环境22",
          "env_region": "xxx",
          "os_type": "LINUX",
          "sub_app_id": "b554711fb4774bf98cfbdfa955a2d640",
          "sub_app_name": "sub-888"
        }
      ],
      "vpc_id": " 6681507e-779e-4d0d-9421-5df07b95cca6 "
    },
    {
      "addresses": [
        {
          "host_ip": "1.3.4.5",
          "ip_type": "fixed",
          "ip_version": 4,
          "mac": null
        }
      ],
      "agent_state": "UNINSTALLED",
      "cloud_vendors": "His",
      "env_ids": [
        "63c2195e9da846258b113205184b2b53"
      ],
      "id": "2c6fd895c88742559f2fd6c57817cf93",
      "resource_id": "aom_2c6fd895c88742559f2fd6c57817cf93",
      "topology": [
        {
          "app_id": "07f6836530e24efdab068aacef933d4b",
          "app_name": "test91",
          "component_id": "b218263a62554ad6aa976908e4990cf3",
          "component_name": "组件99",
          "env_id": "63c2195e9da846258b113205184b2b53",
          "env_name": "环境22",
          "env_region": "xxx",
          "os_type": "LINUX",
          "sub_app_id": "b554711fb4774bf98cfbdfa955a2d640",
          "sub_app_name": "sub-888"
        }
      ]
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": null
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
