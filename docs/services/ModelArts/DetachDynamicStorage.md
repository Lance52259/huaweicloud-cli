# DetachDynamicStorage

动态卸载Notebook存储接口用于从运行中的Notebook实例中卸载已挂载的动态存储实例。

适用场景：用户需要清理或重新组织Notebook实例的挂载资源时，可通过此接口卸载指定的存储实例。使用该接口的前提条件是用户已登录系统并具有访问目标Notebook实例的权限，同时Notebook实例必须处于运行状态且存储实例处于MOUNTED / UNMOUNT_FAILED / MOUNT_FAILED状态。调用该接口后，系统将卸载指定的存储实例，Notebook容器将无法再操作存储中的文件或对象，但存储中的文件或对象保持不变。若用户无权限访问指定实例或Notebook实例未运行，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/notebooks/{{instance_id}}/storage/{{storage_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：Notebook实例ID。ID格式为通用唯一识别码（Universally Unique Identifier，简称UUID），可通过调用[[查询Notebook实例列表接口](https://support.huaweicloud.com/api-modelarts/ListNotebooks.html#section0)](tag:hc)[[查询Notebook实例列表接口](https://support.huaweicloud.com/intl/zh-cn/api-modelarts/ListNotebooks.html#section0)](tag:hk)获取。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --storage_id
    required    string    path    **参数解释**：存储ID。ID格式为通用唯一识别码（Universally Unique Identifier，简称UUID）。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts DetachDynamicStorage --cli-profile=profileName --project_id=value --instance_id=value --storage_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
  "status": "UNMOUNTING",
  "uri": "obs://pfs-name/dir/to/mount/"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
