# AssociateGeipSegmentInstance

全域弹性公网IP段绑定后端实例

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/global-eip-segments/{{global_eip_segment_id}}/associate-instance`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    -
  --global_eip_segment_id
    required    string    path    -
  --global_eip_segment.instance_id
    required    string    body    实例ID
  --global_eip_segment.instance_type
    required    string    body    支持绑定的实例类型
  --global_eip_segment.project_id
    required    string    body    项目ID，获取项目ID请参见[获取项目ID](https://support.huaweicloud.com/api-vpc/vpc_api_0011.html)
  --global_eip_segment.region
    required    string    body    region
  --global_eip_segment.service_id
    optional    string    body    服务id
  --global_eip_segment.service_type
    optional    string    body    服务类型
```

## 请求示例

1. 执行 `hcloud GEIP AssociateGeipSegmentInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP AssociateGeipSegmentInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "global_eip_segment": {
      "instance_id": "value",
      "instance_type": "value",
      "project_id": "value",
      "region": "value",
      "service_id": "value",
      "service_type": "value"
    }
  },
  "path": {
    "domain_id": "value",
    "global_eip_segment_id": "value"
  }
}
```

```bash
hcloud GEIP AssociateGeipSegmentInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "global_eip_segment": {
    "id": "cc3da1f6-fa84-4161-98f9-89e2563dff27",
    "name": "geip-48bb"
  },
  "job_id": "1d198de9-dded-4de1-89a6-db2ee905487e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
