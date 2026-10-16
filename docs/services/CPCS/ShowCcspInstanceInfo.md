# ShowCcspInstanceInfo

查询密码服务实例列表

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    optional    string    query    密码服务集群ID
  --is_normal
    optional    boolean    query    实例健康状态：
    - **true** : 正常；
    - **false** : 异常
  --limit
    optional    integer    query    指定查询返回记录条数，默认值10
  --name
    optional    string    query    实例名称
  --offset
    optional    integer    query    索引位置，从offset指定的下一条数据开始查询默认值为0
  --sort_dir
    optional    string    query    排序方向，支持以下值：
    - **DESC** : 降序（默认）
    - **ASC** : 升序
  --sort_key
    optional    string    query    排序属性，目前支持以下属性：
    - **create_time** : 实例创建时间（默认）
  --status
    optional    integer    query    实例的服务状态:
    - **enable** : 启用；
    - **disable** : 停用
```

## 请求示例

1. 执行 `hcloud CPCS ShowCcspInstanceInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS ShowCcspInstanceInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "is_normal": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "status": 1
  }
}
```

```bash
hcloud CPCS ShowCcspInstanceInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    满足条件的实例总数
  result.[N].instance_id
    string    实例ID
  result.[N].resource_id
    string    cbc资源id
  result.[N].instance_name
    string    实例名称
  result.[N].service_type
    string    实例所属的服务
  result.[N].cluster_id
    string    实例所属的集群的ID
  result.[N].is_normal
    boolean    实例的健康状态
  result.[N].status
    string    实例的服务状态
  result.[N].image_name
    string    实例的镜像名称
  result.[N].specification
    string    实例的虚机规格
  result.[N].az
    string    az
  result.[N].expired_time
    integer    超期时间
  result.[N].create_time
    integer    实例的创建时间，UNIX时间戳，单位毫秒
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "az": "test-az",
      "cluster_id": "f05e0ae4b4bb442c82d4b8a0f16c4f84",
      "create_time": 1752826659000,
      "expired_time": 1755532799000,
      "image_name": "xasj-vMAuth1.0_X86_HCE_build20250717_MAuth3.1.1.1",
      "instance_id": "5e1da516-579a-4ac2-9775-ea6f803a2680",
      "instance_name": "fvgbhnm-0",
      "is_normal": true,
      "resource_id": "373e8aa5-cade-457a-bd97-de13bc7eb058",
      "service_type": "COLLA_SIGN",
      "specification": "s6.large.2",
      "status": "ENABLE"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
