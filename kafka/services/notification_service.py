import json, os
from datetime import datetime, timezone
from confluent_kafka import Consumer, Producer

BOOTSTRAP = os.environ['BOOTSTRAP']
MESSAGES = {
    'stock_rejected': 'Article indisponible, commande refusée',
    'payment_succeeded': 'Paiement accepté, commande confirmée',
    'payment_failed': 'Paiement refusé, commande annulée',
}
consumer = Consumer({'bootstrap.servers': BOOTSTRAP, 'group.id': 'notification-group',
                     'auto.offset.reset': 'earliest', 'enable.auto.commit': False})
producer = Producer({'bootstrap.servers': BOOTSTRAP, 'acks': 'all',
                     'enable.idempotence': True})
consumer.subscribe(['inventory-events', 'payments'])

while True:
    msg = consumer.poll(1.0)
    if msg is None:
        continue
    if msg.error():
        print('erreur:', msg.error(), flush=True)
        continue
    event = json.loads(msg.value())
    text = MESSAGES.get(event['event_type'])
    if text:
        out = {'order_id': event['order_id'], 'type': event['event_type'], 'message': text,
               'timestamp': datetime.now(timezone.utc).isoformat()}
        producer.produce('notifications', key=event['order_id'], value=json.dumps(out))
        producer.flush()
        print(event['order_id'], '->', text, flush=True)
    consumer.commit(message=msg)