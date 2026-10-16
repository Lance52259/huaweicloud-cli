# ListCloudPhoneImages

根据项目ID查询可用的手机镜像。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cloud-phone/phone-images`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_type
    optional    string    query    镜像类型 公共镜像：public 私有镜像：private 共享镜像：share 所有类型镜像：all
  --limit
    optional    integer    query    每页返回的镜像个数。取值范围：1~500（默认值为500），一般设置为10、20、50。 当image_type传all时，分页返回顺序按公共镜像：public 私有镜像，private 共享镜像：share
  --marker
    optional    string    query    分页标记。
```

## 请求示例

```bash
hcloud CPH ListCloudPhoneImages --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  phone_images.[N].image_name
    string    手机镜像名称，不超过128个字节。
  phone_images.[N].os_type
    string    镜像操作系统类型，不超过16个字节。
  phone_images.[N].is_public
    integer    镜像类型。
    - 1：公有镜像
    - 2 ：私有镜像
  phone_images.[N].os_name
    string    手机操作系统，不超过36个字节。
  phone_images.[N].image_label
    string    镜像适用的云手机规格。
    - cloud_phone：适用于physical.rx1.xlarge 类型云手机服务器
    - cloud_phone_1620：适用于physical.kg1.4xlarge.cp类型云手机服务器
    - cloud_game：适用于physical.rx1.xlarge.cg 类型云手游服务器
    - cloud_game_1620：适用于physical.kg1.4xlarge.cg 类型云手游服务器
    - qemu_phone： 适用于physical.rx1.xlarge 类型云手机服务器中 qemu类型云手机规格
  phone_images.[N].image_id
    string    手机镜像唯一标识ID，不超过32个字节。
  phone_images.[N].is_support_encrypt
    boolean    当前镜像是否支持文件级加密。
  phone_images.[N].receive_status
    integer    共享镜像接收状态（0: 待接收，1: 已接收，2: 已拒绝）
  page_info.next_marker
    string    返回下一页查询marker。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "next_marker": "string"
  },
  "phone_images": [
    {
      "image_id": "20032420200401a60b0003a99684b8ea",
      "image_label": "cloud_game",
      "image_name": "AOSP",
      "is_public": 1,
      "os_name": "AOSP7.1.1",
      "os_type": "aosp"
    },
    {
      "image_id": "20032120200330a20b000eae5b8c01e6",
      "image_label": "cloud_phone",
      "image_name": "AOSP",
      "is_public": 1,
      "os_name": "AOSP7.1.1",
      "os_type": "aosp"
    },
    {
      "image_id": "be4d231e44d2a4ccf612660a473fe1e3",
      "image_label": "qemu_phone",
      "image_name": "AOSP",
      "is_public": 1,
      "os_name": "AOSP7.0.0",
      "os_type": "aosp"
    }
  ],
  "request_id": "5aac6ab146ba76e5b12a3d00a03a9869"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
