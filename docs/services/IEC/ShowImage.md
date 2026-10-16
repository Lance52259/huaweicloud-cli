# ShowImage

查询镜像详情。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/images/{{image_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --image_id
    required    string    path    镜像ID。
```

## 请求示例

```bash
hcloud IEC ShowImage --cli-profile=profileName --image_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    镜像ID。
  name
    string    镜像名称。
  status
    string    镜像状态。
  disk_format
    string    镜像格式。
  min_disk
    integer    最小系统盘（单位：GB），取值为40～1024GB。
  min_ram
    integer    最小内存（单位：MB），默认值为0。
  owner
    string    镜像所属租户ID。
  protected
    boolean    是否受保护。
  visibility
    string    可见性。
  created_at
    string    创建时间。
  updated_at
    string    更新时间。
  self
    string    镜像链接信息。
  deleted
    boolean    是否是删除的镜像，取值为true或者false。
  virtual_env_type
    string    镜像使用环境类型。
  deleted_at
    string    删除时间，格式为UTC时间。
  relation_job_id
    string    镜像关联的任务ID。
  __imagetype
    string    镜像类型。
    
    取值范围：
    - gold：公有镜像；
    - private：私有镜像。
  __platform
    string    镜像平台分类。
  __os_type
    string    镜像系统类型。
  __os_version
    string    镜像的操作系统具体版本。
  __isregistered
    boolean    是否是注册过的镜像。
  __support_kvm
    string    如果镜像支持KVM，取值为true，否则无该属性。
  __support_kvm_gpu_type
    string    如果镜像是支持KVM虚拟化平台下的GPU类型，取值为“V100_vGPU”或者“RTX5000”，否则无该属性。
  __support_kvm_ascend_310
    string    如果镜像支持AI加速，取值为true，否则无该属性。
  __support_kvm_hi1822_hiovs
    string    如果镜像支持计算增强，取值为true，否则无该属性。
  __support_arm
    string    如果镜像为ARM架构类型，取值为true，否则无该属性。
  hw_firmware_type
    string    镜像启动模式，取值为uefi或bios，不指定时无该属性。
  data_source
    string    镜像来源。
    
    - 来源边缘实例：instance:<实例id>
    - 来源IMS：ims:<镜像id>:<region id>
  __support_gpu_t4
    string    如果镜像支持GPU T4类型，取值为true，否则无该属性。
  origin_region_info.region_id
    string    区域ID
  origin_region_info.image_id
    string    镜像ID
  edge_region_info.[N].region_id
    string    区域ID
  edge_region_info.[N].image_id
    string    镜像ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "__imagetype": "private",
  "__isregistered": true,
  "__os_type": "Linux",
  "__os_version": "CentOS 7.4 64bit",
  "__platform": "CentOS",
  "__support_arm": "true",
  "__support_gpu_t4": "true",
  "created_at": "2020-12-30T03:23:29Z",
  "data_source": "instance:a7c6deda-99eb-4f58-b7b4-04a36b75401b",
  "deleted": false,
  "deleted_at": "",
  "disk_format": "zvhd2",
  "edge_region_info": [
    {
      "image_id": "8c056af4-738e-46c0-8474-6c4758fe038d",
      "region_id": "region.edgecloud"
    }
  ],
  "hw_firmware_type": "uefi",
  "id": "633724a7-4a4e-11eb-8f73-fa1640aee23e",
  "min_disk": 40,
  "min_ram": 0,
  "name": "ces",
  "origin_region_info": {
    "image_id": "ea882319-3c1f-4296-9488-8c2e3a5c3056",
    "region_id": "edgecloud1"
  },
  "owner": "2b76febbe5d34eac85d26435c1f15809",
  "protected": false,
  "self": "/v1/self/633724a7-4a4e-11eb-8f73-fa1640aee23e",
  "status": "active",
  "updated_at": "2020-12-30T03:30:36Z",
  "virtual_env_type": "FusionCompute",
  "visibility": "private"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
