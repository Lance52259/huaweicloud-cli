# CheckQuota

配额校验，购买服务器前可用调用该接口，校验本次创建服务器资源是否足够。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/check/quota`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --disk_num
    required    integer    query    单台实例所需的磁盘数量（最大系统盘1块、数据盘10块）。
  --disk_size
    required    integer    query    单台实例所需的磁盘大小（最大系统盘1块*1024、数据盘10块*32768）。
  --product_id
    required    string    query    产品id。
  --subscription_num
    required    integer    query    订单需要创建总实例数、订购数量。
  --cluster_id
    optional    string    query    云专属分布式存储池id。
  --deh_id
    optional    string    query    主机id。
  --flavor_id
    optional    string    query    规格id。
  --is_period
    optional    boolean    query    是否包周期。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp CheckQuota --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp CheckQuota --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "deh_id": "value",
    "disk_num": 1,
    "disk_size": 1,
    "flavor_id": "value",
    "is_period": true,
    "product_id": "value",
    "subscription_num": 1
  }
}
```

```bash
hcloud WorkspaceApp CheckQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_enough
    boolean    配额是否足够true：足够 false：不足。
  quota_remainder.[N].type
    string    配额-资源类型：
    * GPU_INSTANCES：GPU资源实例数，单位个。
    * INSTANCES：普通实例数，单位个。
    * VOLUME_GIGABYTES：磁盘总容量，单位GB。
    * VOLUMES：磁盘数量，单位个。
    * CORES：CPU数量，单位个。
    * MEMORY：内存容量，单位MB。
  quota_remainder.[N].remainder
    integer    剩余配额。
  quota_remainder.[N].need
    integer    所需配额。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_enough": true,
  "quota_remainder": [
    {
      "need": 1,
      "remainder": 490,
      "type": "INSTANCES"
    },
    {
      "need": 60,
      "remainder": 69360,
      "type": "VOLUME_GIGABYTES"
    },
    {
      "need": 1,
      "remainder": 9990,
      "type": "VOLUMES"
    },
    {
      "need": 2,
      "remainder": 39980,
      "type": "CORES"
    },
    {
      "need": 4096,
      "remainder": 99959040,
      "type": "MEMORY"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
