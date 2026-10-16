# ListElasticCloudPhoneModels

查询弹性云手机实例的规格列表。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/elastic-cloud-phone-models`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页返回的资源个数。取值范围：1~100（默认值为100），一般设置为10、20、50。
  --marker
    optional    string    query    分页标记。
  --os_type
    optional    string    query    操作系统类型
```

## 请求示例

```bash
hcloud CPH ListElasticCloudPhoneModels --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID
  models.[N].name
    string    弹性云手机实例的规格名称，不超过64个字节
  models.[N].version
    string    弹性云手机实例规格版本
  models.[N].type
    string    规格类型。
  models.[N].os_type
    string    操作系统类型
  models.[N].cpu
    integer    CPU核数
  models.[N].memory
    integer    内存大小，单位：MB
  models.[N].resolution
    string    分辨率，不超过16个字节
  models.[N].dpi
    integer    每英寸点数
  models.[N].fps
    integer    渲染帧率。
  models.[N].gpu
    string    GPU型号/显存大小
  models.[N].min_rate
    string    基准带宽，单位Mbps
  models.[N].max_rate
    string    最大带宽，单位Mbps
  models.[N].support_image_versions.[N]
    array<string>    支持的镜像版本。
  models.[N].resource_type_code
    string    云资源类型编码
  models.[N].resource_spec_code
    string    云资源规格编码
  models.[N].free_volume_quota
    integer    弹性实例磁盘的免费配额，单位GB
  page_info.next_marker
    string    返回下一页查询地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "models": [
    {
      "cpu": 2,
      "dpi": 320,
      "fps": 60,
      "free_volume_quota": 30,
      "gpu": "1 * D1-28P / 1 * 1.1G",
      "max_rate": 10240,
      "memory": 4097,
      "min_rate": 2048,
      "name": "cg7.lite",
      "os_type": "Android",
      "resolution": "720x1280",
      "resource_spec_code": "cg7.lite",
      "resource_type_code": "hws.resource.type.phone_instance",
      "support_image_versions": [
        "Android 14"
      ],
      "type": "Common",
      "version": "通用版"
    }
  ],
  "page_info": {
    "next_marker": "xxxxxxxxxxxxxxxxxxxxxxxxxx"
  },
  "request_id": "e0dd77cb688743468599487ca2a1c738"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
