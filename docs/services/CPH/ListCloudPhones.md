# ListCloudPhones

分页查询云手机，云手机列表按照创建时间进行降序排列。分页查询可以指定offset以及limit。如果不存在云手机，则返回空列表。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cloud-phone/phones`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页返回的资源个数。取值范围：1~200（默认值为100），一般设置为10、20、50。
  --offset
    optional    integer    query    偏移量为一个大于等于0整数，表示查询该偏移量后面的所有的资源数，默认值为0。
  --phone_name
    optional    string    query    云手机名称，支持模糊查询。
  --server_id
    optional    string    query    云手机服务器的唯一标识。
  --status
    optional    integer    query    云手机状态。
    - 1：创建中
    - 2：运行中
    - 3：重置中
    - 4：重启中
    - 6：冻结
    - 7：正在关机
    - 8：已关机
    - -5：重置失败
    - -6：重启失败
    - -7：手机异常
    - -8：创建失败
    - -9：关机失败
  --type
    optional    integer    query    云手机类型。
    - 0：普通云手机
```

## 请求示例

1. 执行 `hcloud CPH ListCloudPhones --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH ListCloudPhones --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "phone_name": "value",
    "server_id": "value",
    "status": 1,
    "type": 1
  }
}
```

```bash
hcloud CPH ListCloudPhones --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  phones.[N].phone_name
    string    云手机的名称，不超过65个字符。
  phones.[N].server_id
    string    云手机所在的服务器ID，不超过32个字节。
  phones.[N].phone_id
    string    云手机的唯一标识，不超过32个字节。
  phones.[N].phone_model_name
    string    云手机规格名称，不超过64个字节。
  phones.[N].image_id
    string    云手机镜像ID，不超过32个字节。
  phones.[N].image_version
    string    镜像版本。
  phones.[N].vnc_enable
    string    云手机是否开启VNC服务。
    - true：开启
    - false：不开启
  phones.[N].status
    integer    云手机状态。
    - 1：创建中
    - 2：运行中
    - 3：重置中
    - 4：重启中
    - 6：冻结
    - 7：正在关机
    - 8：已关机
    - -5：重置失败
    - -6：重启失败
    - -7：手机异常
    - -8：创建失败
    - -9：关机失败
  phones.[N].type
    integer    云手机类型。
    - 0：普通云手机
    - 1：试玩云手机
  phones.[N].imei
    string    imei码。
  phones.[N].traffic_type
    string    手机路由类型。
    - direct：默认路由
    - routing：路由到编码容器
  phones.[N].volume_mode
    integer    手机物理磁盘是否独立。
    - 0：不独立
    - 1：独立
  phones.[N].availability_zone
    string    云手机服务器所在的可用区。[如上海一可用区1为cn-east-3a。](tag:hws,hws_hk,cmcc,ctc)
  phones.[N].metadata.order_id
    string    订单ID，不超过64个字节。
  phones.[N].metadata.product_id
    string    产品ID，不超过64个字节。
  phones.[N].has_encrypt
    boolean    当前手机是否开启文件级加密
  phones.[N].create_time
    string    创建时间，
    时间格式为UTC。
  phones.[N].update_time
    string    更新时间，
    时间格式为UTC。
  request_id
    string    请求的唯一标识ID。
  count
    integer    实例总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "phones": [
    {
      "availability_zone": "xxxxxx",
      "create_time": "2017-10-10T00:00:00Z",
      "image_id": "88b8449b896f3a4f0ad57222dd91909",
      "image_version": "AOSP 7.0",
      "imei": "869287243397729",
      "metadata": {
        "order_id": "CS1710111105S8IPB",
        "product_id": "00301-25217-0--0"
      },
      "phone_id": "1234567b8bab40ffb711234cb80d0234",
      "phone_model_name": "AOSP-1U4G15G-001",
      "phone_name": "mobile-0001",
      "server_id": "88b8449b896f3a4f0ad57222dd91909",
      "status": 2,
      "traffic_type": "direct",
      "type": 0,
      "update_time": "2018-10-10T00:00:00Z",
      "vnc_enable": "true",
      "volume_mode": 0
    }
  ],
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
