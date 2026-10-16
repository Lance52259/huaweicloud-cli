# ListCommonPools

查询公共池列表

- 云服务：EIP（EIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/eip/publicip-pools/common-pools`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fields
    optional    array<string>    query    显示，形式为"fields=id&fields=name&..."
     支持字段：id/name/status/type/used/allow_share_bandwidth_types/public_border_group/description
  --limit
    optional    integer    query    每页返回的个数取值范围：0~[2000]，其中2000为局点差异项，具体取值由局点决定
  --name
    optional    string    query    公共池名称
  --offset
    optional    integer    query    分页查询起始的资源序号
  --public_border_group
    optional    string    query    公共池位于中心还是边缘
```

## 请求示例

1. 执行 `hcloud EIP ListCommonPools/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP ListCommonPools/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "fields": [
      "value1"
    ],
    "limit": 1,
    "name": "value",
    "offset": 1,
    "public_border_group": "value"
  }
}
```

```bash
hcloud EIP ListCommonPools/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  common_pools.[N].name
    string    公共池名字
  common_pools.[N].status
    string    状态
  common_pools.[N].type
    string    公共池类型，如bgp，sbgp等
  common_pools.[N].used
    integer    已经使用的ip数量
  common_pools.[N].public_border_group
    string    功能说明：表示中心站点资源或者边缘站点资源
    取值范围： center、边缘站点名称
    约束：publicip只能绑定该字段相同的资源
  common_pools.[N].id
    string    默认不展示，取值, 公共池ID
  common_pools.[N].allow_share_bandwidth_types.[N]
    array<string>    功能说明：表示此publicip可以加入的共享带宽类型列表，如果为空列表，则表示该
              publicip不能加入任何共享带宽
    约束：publicip只能加入到有该带宽类型的共享带宽中
  request_id
    string    本次请求的编号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "common_pools": [
    {
      "allow_share_bandwidth_types": [
        "share"
      ],
      "name": "5_bgp",
      "public_border_group": "center",
      "status": "active",
      "type": "bgp",
      "used": 99
    }
  ],
  "request_id": "4a06c169-cc67-4d94-a786-2d70ef09b100"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
