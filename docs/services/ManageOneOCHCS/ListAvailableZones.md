# ListAvailableZones

查询资源池下的可用分区列表。


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/serviceaccess/v3.0/available-zones`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --access_status
    optional    string    query    云资源池接入状态，有以下四种状态，init，connected，deprecated，deleted；取值为init时，为第一次接入查询，第一次接入需要从FusionSphere OpenStack进行查询。
  --cloud_infra_id
    optional    string    query    云资源池 ID，长度范围0~64字符。
  --cloud_infra_type
    optional    string    query    云资源池类型，类型有：NFVI，VMWARE，FUSION_CLOUD，HWS，VRM，Power-VM，Hyper-V和CRS。
  --region_id
    optional    string    query    Region ID，长度范围0~32字符。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ListAvailableZones --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListAvailableZones --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "access_status": "value",
    "cloud_infra_id": "value",
    "cloud_infra_type": "value",
    "region_id": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ListAvailableZones --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": [
    {
      "id": "cn-region-1",
      "name": "cn-region-1",
      "status": "normal",
      "type": "openstack",
      "verions": "6.0"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
