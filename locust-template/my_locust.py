from locust import HttpUser, task, between


class LoadTesting(HttpUser):
    wait_time = between(0.5, 1.5)

    @task
    def users_mongo(self):
        self.client.get("/api/redis_mongo/get_users_mongo", name="Mongo")

    @task
    def users_redis(self):
        self.client.get("/api/redis_mongo/get_users_redis", name="Redis")  