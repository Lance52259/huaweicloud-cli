# UpdateGlobalEipSegment

更新全域弹性公网IP段

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`PUT /v3/{{domain_id}}/global-eip-segments/{{global_eip_segment_id}}`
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
  --global_eip_segment.description
    optional    string    body    - 功能说明：用户自定义的资源描述
    - 约束：
      - 值的长度最大512字符，由数字、字母、中文、_(下划线)、-（中划线）、.（点）组成。
  --global_eip_segment.name
    optional    string    body    - 功能说明：全域弹性公网IP段名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
```

## 请求示例

1. 执行 `hcloud GEIP UpdateGlobalEipSegment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP UpdateGlobalEipSegment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "global_eip_segment": {
      "description": "value",
      "name": "value"
    }
  },
  "path": {
    "domain_id": "value",
    "global_eip_segment_id": "value"
  }
}
```

```bash
hcloud GEIP UpdateGlobalEipSegment --cli-profile=profileName --cli-jsonInput=request.json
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
    "name": "geip-48cc"
  },
  "job_id": "8b79a692-2a37-4508-a7a9-6d33d1028cb3"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
