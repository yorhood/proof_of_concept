import json, os, random, uuid
from datetime import datetime, timezone
from confluent_kafka import Consumer, Producer

BOOTSTRAP = os.environ['BOOTSTRAP']
consumer = Consumer({'bootstrap.servers': BOOTSTRAP, 'group.id': 'payment-group',
                     'auto.offset.reset': 'earliest', 'enable.auto.commit': False})
producer = Producer({'bootstrap.servers': BOOTSTRAP, 'acks': 'all',
                     'enable.idempotence': True})
consumer.subscribe(['inventory-events'])

while True:
    msg = consumer.poll(1.0)
    if msg is None:
        continue
    if msg.error():
        print('erreur:', msg.error(), flush=True)
        continue
    event = json.loads(msg.value())
    if event['event_type'] == 'stock_reserved':
        status = 'payment_failed' if random.random() < 0.1 else 'payment_succeeded'
        out = {'event_type': status, 'order_id': event['order_id'],
               'payment_id': 'pay-' + uuid.uuid4().hex[:8],
               'timestamp': datetime.now(timezone.utc).isoformat()}
        producer.produce('payments', key=event['order_id'], value=json.dumps(out))
        producer.flush()
        print(status, event['order_id'], flush=True)
    consumer.commit(message=msg)