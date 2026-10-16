# ListImages

根据不同条件查询镜像列表，例:

-  查询已注册的私有镜像列表: visibility=private
- 公共镜像: visibility=public

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/images`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --__imagetype
    optional    string    query    镜像类型，目前支持以下类型：
    
    - 公共镜像：gold 
    - 私有镜像：private
  --__isregistered
    optional    string    query    镜像是否可用，取值为true/false。
    > 查询公共镜像时，该参数无效。
  --__os_type
    optional    string    query    镜像系统类型，取值如下：
    
    - Linux
    - Windows
    - Other
  --__support_arm
    optional    string    query    如果镜像为ARM架构类型，取值为true，否则无该属性。
  --__support_gpu_t4
    optional    string    query    如果镜像支持GPU T4，取值为true，否则无该属性。
  --__support_kvm
    optional    string    query    如果镜像支持KVM，取值为true，否则无该属性。
  --__support_kvm_ascend_310
    optional    string    query    如果镜像支持AI加速，取值为true，否则无该属性。
  --__support_kvm_gpu_type
    optional    string    query    如果镜像是支持KVM虚拟化平台下的GPU类型，取值为“V100_vGPU”或者“RTX5000”，否则无该属性。
  --__support_kvm_hi1822_hiovs
    optional    string    query    如果镜像支持计算增强，取值为true，否则无该属性。
  --id
    optional    string    query    镜像ID，精确匹配。
  --limit
    optional    integer    query    用于分页，表示查询几条镜像记录，取值为正整数，最大（默认）取值为500
  --name
    optional    string    query    镜像名称，匹配规则为精确匹配。
  --offset
    optional    integer    query    用于分页，表示查询偏移量，表示从整个列表查询结果中的该位置向后进行查询，并非页数偏移，默认取值为0，表示查询第一页。
  --protected
    optional    string    query    镜像是否是受保护，取值为true/false，一般查询公共镜像时候取值为true，查询私有镜像可以不指定。
  --sort_dir
    optional    string    query    用于排序，表示升序还是降序，取值为asc和desc，与sort_key一起组合使用，默认为降序desc。
  --sort_key
    optional    string    query    用于排序，表示按照哪个字段排序，取值为镜像属性name、status、disk_format、created_at，默认取值为created_at。
  --status
    optional    string    query    镜像状态。取值如下：
    
    - saving：表示镜像正在上传文件到后端存储 
    - deleted：表示镜像已经删除 
    - killed：表示镜像上传错误 
    - active：表示镜像可以正常使用
  --virtual_env_type
    optional    string    query    镜像使用环境类型。
    
    目前仅支持系统盘镜像，取值为：FusionCompute
  --visibility
    optional    string    query    是否被其他租户可见，取值如下：
    
    - public：公共镜像 
    - private：私有镜像
```

## 请求示例

1. 执行 `hcloud IEC ListImages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC ListImages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "__imagetype": "value",
    "__isregistered": "value",
    "__os_type": "value",
    "__support_arm": "value",
    "__support_gpu_t4": "value",
    "__support_kvm": "value",
    "__support_kvm_ascend_310": "value",
    "__support_kvm_gpu_type": "value",
    "__support_kvm_hi1822_hiovs": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "protected": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "virtual_env_type": "value",
    "visibility": "value"
  }
}
```

```bash
hcloud IEC ListImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  images.[N].id
    string    镜像ID。
  images.[N].name
    string    镜像名称。
  images.[N].status
    string    镜像状态。
  images.[N].disk_format
    string    镜像格式。
  images.[N].min_disk
    integer    最小系统盘（单位：GB），取值为40～1024GB。
  images.[N].min_ram
    integer    最小内存（单位：MB），默认值为0。
  images.[N].owner
    string    镜像所属租户ID。
  images.[N].protected
    boolean    是否受保护。
  images.[N].visibility
    string    可见性。
  images.[N].created_at
    string    创建时间。
  images.[N].updated_at
    string    更新时间。
  images.[N].self
    string    镜像链接信息。
  images.[N].deleted
    boolean    是否是删除的镜像，取值为true或者false。
  images.[N].virtual_env_type
    string    镜像使用环境类型。
  images.[N].deleted_at
    string    删除时间，格式为UTC时间。
  images.[N].relation_job_id
    string    镜像关联的任务ID。
  images.[N].__imagetype
    string    镜像类型。
    
    取值范围：
    - gold：公有镜像；
    - private：私有镜像。
  images.[N].__platform
    string    镜像平台分类。
  images.[N].__os_type
    string    镜像系统类型。
  images.[N].__os_version
    string    镜像的操作系统具体版本。
  images.[N].__isregistered
    boolean    是否是注册过的镜像。
  images.[N].__support_kvm
    string    如果镜像支持KVM，取值为true，否则无该属性。
  images.[N].__support_kvm_gpu_type
    string    如果镜像是支持KVM虚拟化平台下的GPU类型，取值为“V100_vGPU”或者“RTX5000”，否则无该属性。
  images.[N].__support_kvm_ascend_310
    string    如果镜像支持AI加速，取值为true，否则无该属性。
  images.[N].__support_kvm_hi1822_hiovs
    string    如果镜像支持计算增强，取值为true，否则无该属性。
  images.[N].__support_arm
    string    如果镜像为ARM架构类型，取值为true，否则无该属性。
  images.[N].hw_firmware_type
    string    镜像启动模式，取值为uefi或bios，不指定时无该属性。
  images.[N].data_source
    string    镜像来源。
    
    - 来源边缘实例：instance:<实例ID>
    - 来源IMS：ims:<镜像ID>:<region ID>
  images.[N].__support_gpu_t4
    string    如果镜像支持GPU T4类型，取值为true，否则无该属性。
  images.[N].__support_amd
    string    是否是AMD架构类型的镜像。取值为“true”或者“false”。
  total
    integer    列表元素个数，分页查询时返回总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "images": [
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
      "hw_firmware_type": "uefi",
      "id": "633724a7-4a4e-11eb-8f73-fa1640aee23e",
      "min_disk": 40,
      "min_ram": 0,
      "name": "ces",
      "owner": "2b76febbe5d34eac85d26435c1f15809",
      "protected": false,
      "self": "/v1/self/633724a7-4a4e-11eb-8f73-fa1640aee23e",
      "status": "active",
      "updated_at": "2020-12-30T03:30:36Z",
      "virtual_env_type": "FusionCompute",
      "visibility": "private"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
