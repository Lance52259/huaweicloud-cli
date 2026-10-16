# ListCloudPhoneModels

查询或统计云手机的规格列表。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cloud-phone/phone-models`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页返回的资源个数。取值范围：1~100（默认值为100），一般设置为10、20、50。
  --offset
    optional    integer    query    偏移量为一个大于等于0整数，表示查询该偏移量后面的所有的资源数，默认值为0。
  --status
    optional    integer    query    规格状态
    - 0：下线状态
    - 1：正常使用
    不传该参数表示查询所有状态的规格。
```

## 请求示例

```bash
hcloud CPH ListCloudPhoneModels --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  phone_models.[N].server_model_name
    string    云手机服务器的规格名称，不超过64个字节。
  phone_models.[N].phone_model_name
    string    云手机的规格名称，不超过64个字节。
  phone_models.[N].status
    integer    规格状态。
    - 1 表示正常使用状态
    - 0 表示已下线状态
    已下线的规格不可用来购买云手机服务器
  phone_models.[N].cpu
    integer    CPU核数。
  phone_models.[N].memory
    integer    内存大小，单位：MB。
  phone_models.[N].disk
    integer    系统存储大小，单位：GiB。
  phone_models.[N].resolution
    string    分辨率，不超过16个字节。
  phone_models.[N].extend_spec
    string    扩展描述，不超过512个字节。
  phone_models.[N].spec_code
    string    规格名称，不超过64个字节。
  phone_models.[N].phone_capacity
    integer    当前云手机规格包含的云手机个数。
  phone_models.[N].image_label
    string    镜像类型，只支持如下类型：
    - qemu_phone
    - cloud_phone
    - cloud_phone_1620
    - cloud_game
    - cloud_game_1620
  phone_models.[N].product_type
    integer    产品类型。
    - 0：云手机
    - 1：云手游
  phone_models.[N].phone_model_version
    integer    规格版本：
    - 0：规格1.0
    - 1：规格2.0
  phone_models.[N].dpi
    integer    每英寸点数。
  phone_models.[N].fps
    string    渲染帧率。
  phone_models.[N].volume_mode
    integer    手机物理磁盘是否独立。
    - 0：不独立
    - 1：独立
  phone_models.[N].render_fps
    integer    渲染帧率。
  phone_models.[N].stream_fps
    integer    出流帧率。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "phone_models": [
    {
      "cpu": 2,
      "disk": 32,
      "extend_spec": "{\"eip_count\": 1, \"vip_count\":1, \"emulator_type\":0, \"bms_image_id\":\"72460777-7fcb-4cae-8bb5-62d93be86bd7\",\"core_bind_strategy\":\"lxc_qemu_common_hosted_c60\", \"sd_disk\": 1}",
      "image_label": "qemu_phone",
      "memory": 3072,
      "phone_capacity": 60,
      "phone_model_name": "rx1.cp.c60.d32.e1v1.qemu",
      "product_type": 0,
      "render_fps": 60,
      "resolution": "540x960",
      "server_model_name": "physical.rx1.xlarge",
      "spec_code": "rx1.cp.c60.d32.e1v1.qemu",
      "status": 1,
      "stream_fps": 60
    },
    {
      "cpu": 2,
      "disk": 10,
      "extend_spec": "{\"eip_count\": 1, \"vip_count\":1, \"emulator_type\":1,\"thinpool_size_g\":70, \"sharepool_size_g\":650,\"max_share_disk_size_g\":50,\"encode_server_spec\": {\"cpu\": 2,\"memory\": 14448,\"disk\": 10,\"image_id\":\"coderserver_v2.5\", \"port_num\":0},\"core_bind_strategy\":\"common_hosted_c60\"}",
      "image_label": "cloud_phone",
      "memory": 3584,
      "phone_capacity": 60,
      "phone_model_name": "rx1.cp.c60.d10.e1v1",
      "product_type": 0,
      "render_fps": 60,
      "resolution": "720x1280",
      "server_model_name": "physical.rx1.xlarge",
      "spec_code": "rx1.cp.c60.d10.e1v1",
      "status": 1,
      "stream_fps": 60
    }
  ],
  "request_id": "e0dd77cb688743468599487ca2a1c738"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
