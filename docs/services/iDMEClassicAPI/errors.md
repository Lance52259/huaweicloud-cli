# iDMEClassicAPI（iDMEClassicAPI）错误码

该文件为云服务 iDMEClassicAPI 全部操作的公共错误码表，各操作文档的"常见错误码"均引用本文件。

| 错误码 | HTTP状态码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| com.huawei.innovation.rdm.coresdk.basic.listtoolong | 200 | 列表集合长度超限。 | 修改请求参数中ids，确保集合中的元素个数小于1000。 |
| com.huawei.innovation.rdm.coresdk.basic.mongodb.compareVersionVO.notnull | 200 | 比较版本对象（compareVersionVO）不能为空。 | 检查并修改请求参数中params，确保compareVersionVO字段非空。 |
| com.huawei.innovation.rdm.coresdk.basic.mongodb.data.basicVersion.not.exist | 200 | 基础历史版本数据不存在。 | 检查请求参数中的id，确保其对应的数据实例在数据库中存在。 |
| com.huawei.innovation.rdm.coresdk.businesscode.generateCode | 200 | 生成业务编码错误。 | 模型未配置业务编码规则，请配置规则后再调用该接口 |
| com.huawei.innovation.rdm.coresdk.businessversion.checkIn | 200 | [{0}]对象未被检出，无法执行检入操作。 | 请先对目标实例执行检出操作，然后再执行检入。 |
| com.huawei.innovation.rdm.coresdk.businessversion.checkOut.duplicate | 200 | [{0}]对象已被检出，不能重复检出。 | 调用前请检查检出对象的检出状态，避免重复检出。 |
| com.huawei.innovation.rdm.coresdk.businessversion.delete.not.latest.branch | 200 | 非最新分支不能被删除。 | 请确认并指定最新分支执行删除操作。 |
| com.huawei.innovation.rdm.coresdk.businessversion.delete.not.latest.version | 200 | 只能删除最新分支下的最新版本，对象 [{0}]不能被删除。 | 请指定最新分支下的最新版本进行删除。 |
| com.huawei.innovation.rdm.coresdk.businessversion.masterid.not.exist | 200 | 主对象ID（masterId）[{0}]不存在。 | 检查并修改请求参数中的masterId，确保其值为有效的M-V模型实例的主对象ID。 |
| com.huawei.innovation.rdm.coresdk.businessversion.params | 200 | 请求参数为空。 | 检查并修改请求参数中params，确保其非空。 |
| com.huawei.innovation.rdm.coresdk.businessversion.update.checkermodifernotsame | 200 | 当前用户不是该实例数据的修改者，无权更新。 | 请使用与实例中modifier字段一致的用户身份执行修改操作。 |
| com.huawei.innovation.rdm.coresdk.businessversion.workcopynotnull | 200 | 对象已被检出，请先执行检入操作。 | 请先将对象检入，然后再执行当前操作。 |
| com.huawei.innovation.rdm.coresdk.relation.sourceIdIsNull | 200 | 源ID（sourceId）为空。 | 检查并修改请求参数中的sourceId，确保其非空。 |
| com.huawei.innovation.rdm.coresdk.relation.targetTypeIsNull | 200 | 目标类型（targetType）为空。 | 检查并修改请求参数中的targetType，确保其非空。 |
| data.is.checkout | 200 | 对象已被检出，请检入后再执行操作。 | 检查请求参数中的id，确保其对应的实例处于已检入状态，或先执行检入操作。 |
| data.rdmdeleteflag.is.true | 200 | 数据已被标记为删除（rdmdeleteflag为true），ID无效。 | 检查并修改请求参数中的id，确保其为有效的、未被删除的数据实例ID。 |
| id.is.not.null | 200 | ID不能为空。 | 检查并修改请求参数中的id，确保其非空。 |
| IDT.01050001 | 200 | 添加分类失败。 | 检查并修改请求参数中的categoryable.id, 确保其值为有效的数据实例ID。 |
| IDT.01050002 | 200 | 删除分类失败。 | 检查并修改请求参数中的categoryable.id, 确保其值为有效的数据实例ID。 |
| instance.data.is.null | 200 | 实例数据不存在。 | 检查并修改请求参数中的id，确保其对应的数据实例在数据库中存在。 |
| rdm.coresdk.treeable.child.not.exist | 200 | 子项[{0}:{1}]不存在。 | 检查并修改请求参数中的id，确保其值为有效的数据实例ID。 |
| rdm.coresdk.treeable.root.not.exist | 200 | 子项[{0}:[ID: {1}]]的根节点不存在。 | 修改入参节点的id，确保其为拥有父节点的节点ID。 |
| IDT.04000028 | 400 | 请求参数{0}无效。 | 请检查并修改相应的请求参数。 |
| IDT.20000019 | 401 | 请求未授权，鉴权失败。 | 请确认访问应用的信息是否正确。 |
| IDT.20000019 | 403 | 请求被拒绝，鉴权失败。 | 请检查是否正确传递了Token。 |
| IDT.04000002 | 500 | 系统繁忙，请稍后重试。 | 请稍后重试。如问题未解决，请联系技术支持。 |
| IDT.04000035 | 500 | 第三方服务错误 - 服务端错误 | 请联系技术支持。 |
| XDMF.1000000 | 500 | 系统内部发生未知异常。 | 系统错误，请联系技术支持人员。 |

