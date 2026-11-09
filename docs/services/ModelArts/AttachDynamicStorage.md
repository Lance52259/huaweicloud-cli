# AttachDynamicStorage

动态挂载Notebook存储接口支持将存储动态挂载到运行中的Notebook实例的指定文件目录。调用该接口后，系统将在Notebook实例中**异步**挂载指定的存储实例，挂载完成后用户可在容器中以文件系统方式读写存储实例中的文件。若用户无权限访问指定实例或Notebook实例未运行，接口将返回相应的错误信息。

支持的存储类型：
- **对象存储 OBS**：适合直接使用OBS桶作为持久化存储进行AI开发和探索场景，但小文件频繁读写性能较差，**模型训练，大文件解压等场景慎用，此类场景可能会导致Notebook文件操作卡顿**。
- **并行文件系统 PFS**：高性能对象存储文件系统，存储成本低，吞吐量大，能够快速处理高性能计算（HPC）工作负载，**但小文件频繁读写较弱。小文件频繁读写场景可能会导致Notebook文件操作卡顿**
- **高性能弹性文件服务SFS Turbo**：仅支持专属资源池实例挂载，**挂载前需要在资源池网络管理界面中进行网络关联**，支持多个环境使用，可以在多个开发环境、开发环境和训练之间共享。适合探索、实验等非正式生产场景，但不适合重IO读写模型。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/notebooks/{{instance_id}}/storage`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：Notebook实例ID。ID格式为通用唯一识别码（Universally Unique Identifier，简称UUID），可通过调用[[查询Notebook实例列表接口](https://support.huaweicloud.com/api-modelarts/ListNotebooks.html#section0)](tag:hc)[[查询Notebook实例列表接口](https://support.huaweicloud.com/intl/zh-cn/api-modelarts/ListNotebooks.html#section0)](tag:hk)获取。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --category
    required    string    body    **参数解释**：动态挂载存储类型。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - OBS：对象存储服务
    - OBSFS：并行文件系统PFS
    - EFS：高性能弹性文件服务SFS Turbo
    
    **默认取值**：无。
  --mount_path
    required    string    body    **参数解释**：在Notebook实例中挂载的路径。
    **约束限制**：必须是/data目录的子目录。
    **取值范围**：限制长度为256个字符，必须在Notebook的/data/的子目录下。
    **默认取值**：无。
  --uri
    required    string    body    **参数解释**：存储路径，示例：obs://modelarts/notebook/ 或 da669f6e-5591-4c10-b2a7-18d053a75677.sfsturbo.internal:/notebook。
    **约束限制**：并行文件系统PFS 或 高性能弹性文件服务SFS Turbo中合法的挂载路径。
    **取值范围**：限制长度为256个字符。
    **默认取值**：不涉及。
  --efs_id
    optional    string    body    **参数解释**：高性能弹性文件服务SFS Turbo实例id。
    **约束限制**：若category字段为EFS，则此字段必填。
    **取值范围**：合法UUID类型。
    **默认取值**：无
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts AttachDynamicStorage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts AttachDynamicStorage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "category": "OBSFS",
    "efs_id": "string",
    "mount_path": "/data/mnt/path/",
    "uri": "obs://modelarts/notebook/"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts AttachDynamicStorage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  category
    string    **参数解释**：存储类型。可选值为OBS/OBSFS/EFS。
    **取值范围**：不涉及。
  id
    string    **参数解释**：动态挂载实例ID。
    **取值范围**：不涉及。
  mount_path
    string    **参数解释**：在Notebook实例中挂载的路径。
    **取值范围**：不涉及。
  status
    string    **参数解释**：动态挂载状态。
    **取值范围**：枚举类型，取值如下：
    - MOUNTING：挂载中
    - MOUNT_FAILED：挂载失败
    - MOUNTED：已挂载
    - UNMOUNTING：卸载中
    - UNMOUNT_FAILED：卸载失败
    - UNMOUNTED：卸载完成
  uri
    string    **参数解释**：存储路径。
    **取值范围**：不涉及。
  failure_reason
    string    **参数解释**：挂载失败原因，动态挂载状态为MOUNT_FAILED时返回。
    **取值范围**：不涉及。
  efs_id
    string    **参数解释**：EFS存储实例ID。
    **取值范围**：不涉及。
  mount_type
    string    **参数解释**：存储挂载类型。
    **取值范围**：枚举类型，取值如下：
    
    - STATIC:不支持在实例运行期间挂载以及卸载的存储
    - DYNAMIC:支持在实例运行期间挂载以及卸载的存储
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "category": "OBSFS",
  "id": "91dd2d3f-2d92-475f-a375-04636af26cc9",
  "mount_path": "/data/mnt/pfs/",
  "status": "MOUNTING",
  "uri": "obs://pfs-name/dir/to/mount/"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
