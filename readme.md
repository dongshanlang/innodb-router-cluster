# 1.msyql shell 引导MGR集群
## 1. 使用node1引导创建集群
1. reset master
在node2、node3执行
```sql
   RESET MASTER;
```
2. 通过msyqlshell引导集群，
3. 关键步骤：配置所有节点（必须做！）
   1. 配置 node1
      ```js
      dba.configureInstance('root@mysql-mgr-node1:3306')
      ```
      
      提示：
      y
      直接回车（使用 root 账号）
      一路 y
   2. 配置 node2
      ```js
      dba.configureInstance('root@mysql-mgr-node2:3306')
      ```
      同上一路 y
   3. 配置 node3
      ```js
      dba.configureInstance('root@mysql-mgr-node3:3306')
      ```
      同上一路 y
      六、检查所有节点是否合格
      ```js
      dba.checkInstanceConfiguration('root@mysql-mgr-node1:3306')
      dba.checkInstanceConfiguration('root@mysql-mgr-node2:3306')
      dba.checkInstanceConfiguration('root@mysql-mgr-node3:3306')
      ```
      必须全部显示：
      ```plaintext
      status: "ok"
      ```
4. 创建集群（在 node1 执行）
   1. 连接 node1
      ```js
      shell.connect('root@mysql-mgr-node1:3306')
      ```
   2. 创建集群
      ```js
      var cluster = dba.createCluster('myInnoDBCluster')
      ```
      出现：
      ```plaintext
      Cluster successfully created.
      ```
5. 添加 node2、node3 进集群
      添加 node2
      ```js
      cluster.addInstance('root@mysql-mgr-node2:3306')
      ```
      提示：
      选择 Clone (y)
      等待数据同步完成
      添加 node3
      ```js
      cluster.addInstance('root@mysql-mgr-node3:3306')
      ```
      同样选择 Clone (y)
6. 查看集群状态（最终验证）
      ```js
      cluster.status()
      ```
      成功状态：
      status: OK
      primary：node1
      3 个节点全部 ONLINE
      1 主 2 从
      可容忍 1 节点故障
7. 获取cluster命令
     ```
   shell.connect('root@mysql-mgr-node1:3306')
   // 1. 获取已存在的集群（替代 createCluster）
    var cluster = dba.getCluster()

   // 2. 查看集群状态
    cluster.status()  
     ```
8. 集群全部宕机重启后恢复集群
```js
shell.connect('root@mysql-mgr-node1:3306')
// 从完全宕机中重启集群
var cluster = dba.rebootClusterFromCompleteOutage();

// 查看恢复结果
cluster.status();
```
# mysql router引导