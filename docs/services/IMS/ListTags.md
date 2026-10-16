# ListTags

根据不同条件查询镜像标签列表信息。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`GET /v1/cloudimages/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --__imagetype
    optional    string    query    镜像类型，目前支持以下类型：公共镜像：gold私有镜像：private共享镜像：shared 市场镜像：market
  --__os_type
    optional    string    query    镜像系统类型，取值如下：Linux,Windows,Other
  --__platform
    optional    string    query    镜像平台分类。
  --architecture
    optional    string    query    镜像架构类型。取值包括：x86，arm
  --created_at
    optional    string    query    镜像创建时间。支持按照时间点过滤查询，取值格式为“操作符:UTC时间”。
    其中操作符支持如下几种：
    gt：大于
    gte：大于等于
    lt：小于
    lte：小于等于
    eq：等于
    neq：不等于
    时间格式支持：yyyy-MM-ddThh:mm:ssZ或者yyyy-MM-dd hh:mm:ss
    例如，查询创建时间在2018-10-28 10:00:00之前的镜像，可以通过如下条件过滤：
    created_at=gt:2018-10-28T10:00:00Z
  --enterprise_project_id
    optional    string    query    表示查询某个企业项目下的镜像。
  --id
    optional    string    query    镜像ID。
  --limit
    optional    integer    query    用于分页，表示查询几条记录，取值为整数，默认为所有。
  --member_status
    optional    string    query    成员状态。目前取值有accepted、rejected、pending。
  --min_disk
    optional    integer    query    镜像运行需要的最小磁盘，单位为GB 。
  --name
    optional    string    query    镜像名称。
  --page
    optional    integer    query    页码，表示需要查询第几页的数据。默认值为1。
  --status
    optional    string    query    镜像状态。取值如下：
    queued：表示镜像元数据已经创建成功，等待上传镜像文件。
    saving：表示镜像正在上传文件到后端存储。
    deleted：表示镜像已经删除。
    killed：表示镜像上传错误。
    active：表示镜像可以正常使用。
  --updated_at
    optional    string    query    镜像修改时间。支持按照时间点过滤查询，取值格式为“ 操作符:UTC时间”。
    其中操作符支持如下几种：
    gt：大于
    gte：大于等于
    lt：小于
    lte：小于等于
    eq：等于
    neq：不等于
    时间格式支持：yyyy-MM-ddThh:mm:ssZ或者yyyy-MM-dd hh:mm:ss
    例如，查询修改时间在2018-10-28 10:00:00之前的镜像，可以通过如下条件过滤：
    updated_at=gt:2018-10-28T10:00:00Z
  --virtual_env_type
    optional    string    query    镜像使用环境类型：FusionCompute、Ironic、DataImage。
```

## 请求示例

1. 执行 `hcloud IMS ListTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IMS ListTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "__imagetype": "value",
    "__os_type": "value",
    "__platform": "value",
    "architecture": "value",
    "created_at": "value",
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "member_status": "value",
    "min_disk": 1,
    "name": "value",
    "page": 1,
    "status": "value",
    "updated_at": "value",
    "virtual_env_type": "value"
  }
}
```

```bash
hcloud IMS ListTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N]
    array<string>    标签列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    "jjjj.11111",
    "uuuu.22222",
    "234.4",
    "test",
    "image"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
