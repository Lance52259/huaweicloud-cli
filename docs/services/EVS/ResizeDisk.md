# ResizeDisk

扩容一个云硬盘
扩容状态为available的云硬盘时，没有约束限制。
由于兼容性原因导致存在该接口，目前已经废弃。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/cloudvolumes/{{volume_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume_id
    required    string    path    云硬盘ID
  --os-extend.new_size
    required    integer    body    扩容后的云硬盘大小，单位为GB。
    
    扩容后的云硬盘容量范围：大于原有云硬盘容量~云硬盘最大容量（数据盘为32768GB；系统盘为1024GB）
```

## 请求示例

```bash
hcloud EVS ResizeDisk --cli-profile=profileName --project_id=value --volume_id=value --os-extend.new_size=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
