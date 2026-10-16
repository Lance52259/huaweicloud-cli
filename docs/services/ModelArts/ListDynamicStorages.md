# ListDynamicStorages

此接口用于获取指定Notebook实例下挂载的动态存储信息列表。
适用场景：用户需要获取指定Notebook实例下挂载的动态存储的存储id、存储类型、挂载路径、挂载状态等信息的场景。若挂载失败，会返回相应错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/notebooks/{{instance_id}}/storage`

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
```

## 请求示例

```bash
hcloud ModelArts ListDynamicStorages --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current
    integer    **参数解释**：当前页数。
    **取值范围**：正整数。
  data.[N].category
    string    **参数解释**：存储类型。可选值为OBS/OBSFS/EFS。
    **取值范围**：不涉及。
  data.[N].id
    string    **参数解释**：动态挂载实例ID。
    **取值范围**：不涉及。
  data.[N].mount_path
    string    **参数解释**：在Notebook实例中挂载的路径。
    **取值范围**：不涉及。
  data.[N].status
    string    **参数解释**：动态挂载状态。
    **取值范围**：枚举类型，取值如下：
    - MOUNTING：挂载中
    - MOUNT_FAILED：挂载失败
    - MOUNTED：已挂载
    - UNMOUNTING：卸载中
    - UNMOUNT_FAILED：卸载失败
    - UNMOUNTED：卸载完成
  data.[N].uri
    string    **参数解释**：存储路径。
    **取值范围**：不涉及。
  data.[N].failure_reason
    string    **参数解释**：挂载失败原因，动态挂载状态为MOUNT_FAILED时返回。
    **取值范围**：不涉及。
  data.[N].efs_id
    string    **参数解释**：EFS存储实例ID。
    **取值范围**：不涉及。
  data.[N].mount_type
    string    **参数解释**：存储挂载类型。
    **取值范围**：枚举类型，取值如下：
    
    - STATIC:不支持在实例运行期间挂载以及卸载的存储
    - DYNAMIC:支持在实例运行期间挂载以及卸载的存储
  pages
    integer    **参数解释**：总的页数。
    **取值范围**：正整数。
  size
    integer    **参数解释**：每一页的数量。
    **取值范围**：正整数。
  total
    integer    **参数解释**：总的记录数量。
    **取值范围**：非负整数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current": 1,
  "data": [
    {
      "category": "OBSFS",
      "id": "91dd2d3f-2d92-475f-a375-04636af26cc9",
      "mount_path": "/data/mnt/obsfs/",
      "status": "MOUNTED",
      "uri": "obs://bucket-name/dir/to/mount/"
    },
    {
      "category": "EFS",
      "failure_reason": "Connection timed out, exit status 32",
      "id": "16d45f01-36c4-43ad-b686-630ae2141665",
      "mount_path": "/data/mnt/efs/",
      "status": "MOUNT_FAILED",
      "uri": "efa18c35-72f1-48a3-b2f7-7615da361f1a.sfsturbo.internal:/dir/to/mount/"
    }
  ],
  "pages": 1,
  "size": 2,
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
