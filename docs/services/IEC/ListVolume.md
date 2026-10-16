# ListVolume

查询硬盘列表。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/cloudvolumes`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    查询硬盘列表当前页面的数量。 取值范围：0~1000
  --name
    optional    string    query    根据名称查询硬盘列表。
  --offset
    optional    integer    query    查询的偏移量。默认为0
  --status
    optional    string    query    根据状态查询硬盘列表。
```

## 请求示例

1. 执行 `hcloud IEC ListVolume --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC ListVolume --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud IEC ListVolume --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    硬盘数量。
  volumes.[N].id
    string    硬盘ID。
  volumes.[N].status
    string    磁盘状态。
  volumes.[N].size
    integer    磁盘大小。
  volumes.[N].availability_zone
    string    硬盘所属的AZ信息。
  volumes.[N].attachments.[N].attachment_id
    string    挂载信息对应的ID。
  volumes.[N].attachments.[N].device
    string    挂载点。
  volumes.[N].attachments.[N].host_name
    string    边缘硬盘挂载到的边缘实例对应的物理主机的名称。
  volumes.[N].attachments.[N].id
    string    挂载的资源ID。
  volumes.[N].attachments.[N].server_id
    string    硬盘挂载到的边缘实例的ID。
  volumes.[N].attachments.[N].volume_id
    string    磁盘ID。
  volumes.[N].name
    string    磁盘名称。
  volumes.[N].description
    string    描述。
  volumes.[N].volume_type
    string    磁盘类型。
  volumes.[N].bootable
    string    显示这个卷是否可启动。
  volumes.[N].encrypted
    boolean    显示该卷是否已被加密。
  volumes.[N].multiattach
    boolean    磁盘是否多挂载。
  volumes.[N].metadata.{*}
    string    硬盘的元数据。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
