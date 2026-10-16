# ListImageMembers

获取镜像已共享账号列表
- 路径中的project_id为共享账号的租户id
- 路径中的image_id为共享账号的镜像id

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cloud-phone/images/{{image_id}}/members`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_id
    required    string    path    镜像id。
  --limit
    optional    integer    query    每页返回的共享账号个数。取值范围：1~100（默认值为100），一般设置为10、20、50。
  --marker
    optional    string    query    分页标记。
```

## 请求示例

```bash
hcloud CPH ListImageMembers --cli-profile=profileName --project_id=value --image_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  members.[N].create_time
    integer    共享时间
  members.[N].update_time
    integer    更新时间
  members.[N].image_id
    string    镜像ID
  members.[N].member_id
    string    被共享账号的PROJECT_ID
  page_info.next_marker
    string    返回下一页查询marker。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "members": [
    {
      "create_time": 1713320018058,
      "image_id": "23030320230421e300221a2000004167",
      "member_id": "87dc6af96095488d9205b6f31f314b16",
      "update_time": 1713320018058
    },
    {
      "create_time": 1713083265307,
      "image_id": "23030320230421e300221a2000004167",
      "member_id": "6733a7ad58694af18c7ee4820052d63f",
      "update_time": 1713083265307
    }
  ],
  "page_info": {
    "next_marker": "string"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
